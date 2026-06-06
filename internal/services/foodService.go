package services

import (
	"errors"
	"restaurant_manager/config"
	"restaurant_manager/internal/helper"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/schemas"
	"restaurant_manager/internal/validators"
)

type FoodService interface {
	CreateFood(userID uint, food *models.Food) error
	GetFoods(limit, page int) ([]models.Food, error)
	GetFoodsAdmin(userID uint) ([]models.Food, error)
	GetFoodSearch(name string, categoryID uint, minPrice, maxPrice float64) ([]models.Food, error)
	UpdateFood(userID, ID uint, data *schemas.UpdateFood) error
	DeleteFood(userID, ID uint) error
}

type foodService struct{}

func NewFoodService() FoodService {
	return &foodService{}
}

var (
	ErrFoodNotFound = errors.New("Food not found")
)

func (s *foodService) CreateFood(userID uint, food *models.Food) error {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	if err := validators.ValidateFood(food); err != nil {
		return err
	}

	var category models.Category
	if err := config.DB.First(&category, food.CategoryID).Error; err != nil {
		return ErrCategoryNotFound
	}

	if err := config.DB.Create(food).Error; err != nil {
		return err
	}

	return nil
}

func (s *foodService) GetFoods(limit, page int) ([]models.Food, error) {
	var foods []models.Food

	if limit <= 0 {
		limit = 10
	}
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit

	err := config.DB.
		Preload("Category").
		Where("is_available = ?", true).
		Limit(limit).
		Offset(offset).
		Find(&foods).Error

	if err != nil {
		return nil, err
	}

	return foods, nil
}

func (s *foodService) GetFoodsAdmin(userID uint) ([]models.Food, error) {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return nil, ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return nil, ErrPermissionDenied
	}

	var foods []models.Food

	err := config.DB.
		Preload("Category").
		Order("created_at desc").
		Find(&foods).Error

	if err != nil {
		return nil, err
	}

	return foods, nil
}

func (s *foodService) GetFoodSearch(name string, category_id uint, min_price, max_price float64) ([]models.Food, error) {
	var foods []models.Food

	query := config.DB.Model(&models.Food{}).Preload("Category")

	if name != "" {
		query = query.Where("name ILIKE ?", "%"+name+"%")
	}

	if category_id != 0 {
		query = query.Where("category_id = ?", category_id)
	}

	if min_price > 0 {
		query = query.Where("price >= ?", min_price)
	}

	if max_price > 0 {
		query = query.Where("price <= ?", max_price)
	}

	err := query.Order("created_at desc").Find(&foods).Error
	if err != nil {
		return nil, err
	}

	return foods, nil
}

func (s *foodService) UpdateFood(userID, ID uint, data *schemas.UpdateFood) error {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	var food models.Food
	if err := config.DB.First(&food, ID).Error; err != nil {
		return ErrFoodNotFound
	}

	if err := validators.ValidateUpdateFood(data); err != nil {
		return err
	}

	if data.CategoryID != nil {
		var category models.Category
		if err := config.DB.First(&category, *data.CategoryID).Error; err != nil {
			return ErrCategoryNotFound
		}

		food.CategoryID = *data.CategoryID
	}

	if data.Name != nil {
		food.Name = *data.Name
	}

	if data.Description != nil {
		food.Description = *data.Description
	}

	if data.Price != nil {
		food.Price = *data.Price
	}

	if data.ImagePath != nil {
		oldImage := food.ImageURL

		food.ImageURL = *data.ImagePath

		helper.RemoveFile(oldImage)
	}

	if data.IsAvailable != nil {
		food.IsAvailable = *data.IsAvailable
	}

	if err := config.DB.Save(&food).Error; err != nil {
		return err
	}

	return nil
}

func (s *foodService) DeleteFood(userID, Id uint) error {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	var food models.Food
	if err := config.DB.First(&food, Id).Error; err != nil {
		return ErrFoodNotFound
	}

	oldImage := food.ImageURL

	if err := config.DB.Delete(&food).Error; err != nil {
		return err
	}

	helper.RemoveFile(oldImage)

	return nil
}
