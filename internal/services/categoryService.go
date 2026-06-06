package services

import (
	"errors"
	"restaurant_manager/config"
	"restaurant_manager/internal/helper"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/validators"
)

type CategoryService interface {
	CreateCategory(userID uint, category *models.Category) error
	GetCategories() ([]models.Category, error)
	UpdateCategory(userID, id uint, name string) error
	DeleteCategory(userID, id uint) error
}

type categoryService struct{}

func NewCategoryService() CategoryService {
	return &categoryService{}
}

var (
	ErrCategoryAlreadyExists = errors.New("category name already exists")
	ErrCategoryNotFound      = errors.New("category not found")
	ErrPermissionDenied      = errors.New("permission denied")
)

func (s *categoryService) CreateCategory(userID uint, category *models.Category) error {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	var existingCategory models.Category
	if err := config.DB.Where("name = ?", category.Name).First(&existingCategory).Error; err == nil {
		return ErrCategoryAlreadyExists
	}

	if err := validators.ValidateCategory(category.Name); err != nil {
		return err
	}

	if err := config.DB.Create(category).Error; err != nil {
		return err
	}

	return nil
}

func (s *categoryService) GetCategories() ([]models.Category, error) {
	var categories []models.Category

	if err := config.DB.Find(&categories).Error; err != nil {
		return nil, err
	}

	return categories, nil
}

func (s *categoryService) UpdateCategory(userID, Id uint, name string) error {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	var category models.Category
	if err := config.DB.First(&category, Id).Error; err != nil {
		return ErrCategoryNotFound
	}

	if err := validators.ValidateCategory(name); err != nil {
		return err
	}

	if err := config.DB.Model(&category).Update("name", name).Error; err != nil {
		return err
	}

	return nil
}

func (s *categoryService) DeleteCategory(userID, Id uint) error {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	var category models.Category
	if err := config.DB.First(&category, Id).Error; err != nil {
		return ErrCategoryNotFound
	}

	if err := config.DB.Delete(&category).Error; err != nil {
		return err
	}

	return nil
}
