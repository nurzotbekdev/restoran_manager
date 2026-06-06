package services

import (
	"errors"
	"restaurant_manager/config"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/validators"

	"gorm.io/gorm"
)

type OrderItemService interface {
	AddOrderItem(userID uint, item *models.OrderItem) error
	GetOrderItems(userID, orderID uint) ([]models.OrderItem, error)
	UpdateOrderItem(userID, itemID uint, quantity int) error
	DeleteOrderItem(userID, itemID uint) error
	ClearOrderItems(userID, orderID uint) error
	GetOrderItem(userID, itemID uint) (*models.OrderItem, error)
}

type orderItemService struct{}

func NewOrderItemService() OrderItemService {
	return &orderItemService{}
}

var (
	ErrOrderItemNotFound = errors.New("order item not found")
)

func (s *orderItemService) AddOrderItem(userID uint, item *models.OrderItem) error {
	if err := validators.ValidateOrderItem(item); err != nil {
		return err
	}

	var order models.Order

	err := config.DB.
		Where("id = ? AND user_id = ?", item.OrderID, userID).
		First(&order).Error

	if err != nil {
		return ErrOrderNotFound
	}

	if order.Status != "pending" {
		return errors.New("order cannot be modified")
	}

	var food models.Food
	if err := config.DB.First(&food, item.FoodID).Error; err != nil {
		return ErrFoodNotFound
	}

	item.Price = float64(item.Quantity) * food.Price

	tx := config.DB.Begin()

	if err := tx.Create(item).Error; err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Model(&order).Update("total_price", gorm.Expr("total_price + ?", item.Price)).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (s *orderItemService) GetOrderItems(userID, orderID uint) ([]models.OrderItem, error) {
	var items []models.OrderItem

	err := config.DB.
		Preload("Food").
		Joins("JOIN orders ON orders.id = order_items.order_id").
		Where("order_items.order_id = ?", orderID).
		Where("orders.user_id = ?", userID).
		Find(&items).Error

	if err != nil {
		return nil, err
	}

	return items, nil
}

func (s *orderItemService) UpdateOrderItem(userID, itemID uint, quantity int) error {
	if err := validators.ValidateUpdateOrderItem(quantity); err != nil {
		return err
	}

	var item models.OrderItem

	err := config.DB.
		Joins("JOIN orders ON orders.id = order_items.order_id").
		Where("order_items.id = ?", itemID).
		Where("orders.user_id = ?", userID).
		First(&item).Error

	if err != nil {
		return ErrOrderItemNotFound
	}

	item.Quantity = quantity

	if err := config.DB.Save(&item).Error; err != nil {
		return err
	}

	return nil
}

func (s *orderItemService) DeleteOrderItem(userID, itemID uint) error {
	var item models.OrderItem

	err := config.DB.
		Joins("JOIN orders ON orders.id = order_items.order_id").
		Where("order_items.id = ?", itemID).
		Where("orders.user_id = ?", userID).
		Where("orders.status = ?", "pending").
		First(&item).Error

	if err != nil {
		return ErrOrderItemNotFound
	}

	if err := config.DB.Delete(&item).Error; err != nil {
		return err
	}

	return nil
}

func (s *orderItemService) ClearOrderItems(userID, orderID uint) error {
	var order models.Order

	err := config.DB.
		Where("id = ? AND user_id = ?", orderID, userID).
		First(&order).Error

	if err != nil {
		return ErrOrderNotFound
	}

	if order.Status != "pending" {
		return errors.New("order cannot be modified")
	}

	if err := config.DB.
		Where("order_id = ?", orderID).
		Delete(&models.OrderItem{}).Error; err != nil {
		return err
	}

	if err := config.DB.
		Model(&order).
		Update("total_price", 0).Error; err != nil {
		return err
	}

	return nil
}

func (s *orderItemService) GetOrderItem(userID, itemID uint) (*models.OrderItem, error) {
	var item models.OrderItem

	err := config.DB.
		Preload("Food").
		Joins("JOIN orders ON orders.id = order_items.order_id").
		Where("order_items.id = ?", itemID).
		Where("orders.user_id = ?", userID).
		First(&item).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderItemNotFound
		}
		return nil, err
	}

	return &item, nil
}
