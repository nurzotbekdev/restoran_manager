package services

import (
	"errors"
	"restaurant_manager/config"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/schemas"
	"restaurant_manager/internal/security"
	"restaurant_manager/internal/validators"
	"time"
)

type UserService interface {
	Register(user *models.User) error
	Login(email, password string) (string, string, error)
	RefreshToken(refreshToken string) (string, error)
	MyProfile(userID uint) (*models.User, error)
	EditeProfile(userID uint, data *schemas.UserUpdate) error
	Logout(refreshToken, accessToken string) error
	EditRole(adminID uint, userID uint, role string) error
}

type userService struct{}

func NewUserService() UserService {
	return &userService{}
}

var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrPhoneAlreadyExists = errors.New("phone already exists")
	ErrEmailOrPassword    = errors.New("invalid email or password")
	ErrRedis              = errors.New("failed to save refresh token to Redis")
	ErrTokenInvalid       = errors.New("failed to create token")
	ErrUserNotFound       = errors.New("user not found")
	ErrRole               = errors.New("only admin can change roles")
)

func (s *userService) Register(user *models.User) error {
	var existingUser models.User
	if err := config.DB.Where("email = ?", user.Email).First(&existingUser).Error; err == nil {
		return ErrEmailAlreadyExists
	}

	if err := validators.ValidateRegister(user); err != nil {
		return err
	}

	hashed, err := security.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashed

	if err := config.DB.Create(user).Error; err != nil {
		return err
	}

	return nil
}

func (s *userService) Login(email, password string) (string, string, error) {
	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return "", "", ErrEmailOrPassword
	}

	if !security.CheckPassword(user.Password, password) {
		return "", "", ErrEmailOrPassword
	}

	if err := validators.ValidateLogin(email, password); err != nil {
		return "", "", err
	}

	accessToken, err := security.GenerateAccessToken(user.ID)
	if err != nil {
		return "", "", ErrTokenInvalid
	}

	refreshToken, err := security.GenerateRefreshToken(user.ID)
	if err != nil {
		return "", "", ErrTokenInvalid
	}

	err = config.RedisClient.Set(config.Ctx, refreshToken, user.ID, 14*24*time.Hour).Err()
	if err != nil {
		return "", "", ErrRedis
	}

	return accessToken, refreshToken, nil
}

func (s *userService) RefreshToken(refreshToken string) (string, error) {
	_, err := config.RedisClient.Get(config.Ctx, refreshToken).Result()
	if err != nil {
		return "", ErrTokenInvalid
	}

	userID, err := security.ParseRefreshToken(refreshToken)
	if err != nil {
		return "", ErrTokenInvalid
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return "", ErrUserNotFound
	}

	accessToken, err := security.GenerateAccessToken(user.ID)
	if err != nil {
		return "", ErrTokenInvalid
	}

	return accessToken, nil
}

func (s *userService) MyProfile(userID uint) (*models.User, error) {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return nil, ErrUserNotFound
	}

	return &user, nil
}

func (s *userService) EditeProfile(userID uint, data *schemas.UserUpdate) error {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if err := validators.ValidateUpdateProfile(data); err != nil {
		return err
	}

	if data.Name != nil {
		user.Name = *data.Name
	}

	if data.Surname != nil {
		user.Surname = *data.Surname
	}

	if data.Email != nil {

		var existingUser models.User
		if err := config.DB.
			Where("email = ? AND id != ?", *data.Email, userID).
			First(&existingUser).Error; err == nil {
			return ErrEmailAlreadyExists
		}

		user.Email = *data.Email
	}

	if data.Password != nil {
		hashedPassword, err := security.HashPassword(*data.Password)
		if err != nil {
			return err
		}

		user.Password = hashedPassword
	}

	if err := config.DB.Save(&user).Error; err != nil {
		return err
	}

	return nil
}

func (s *userService) Logout(refreshToken, accessToken string) error {
	_ = config.RedisClient.Del(config.Ctx, refreshToken).Err()

	return config.RedisClient.Set(config.Ctx, "blacklist:"+accessToken, "1", 30*time.Minute).Err()
}

func (s *userService) EditRole(adminID uint, userID uint, role string) error {
	var admin models.User
	if err := config.DB.First(&admin, adminID).Error; err != nil {
		return ErrUserNotFound
	}

	if err := validators.ValidateRole(role); err != nil {
		return err
	}

	if admin.Role != "admin" {
		return ErrRole
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	user.Role = role

	if err := config.DB.Save(&user).Error; err != nil {
		return err
	}

	return nil
}
