package services

import (
	"errors"
	"restaurant_manager/config"
	"restaurant_manager/internal/helper"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/schemas"
	"restaurant_manager/internal/validators"

	"gorm.io/gorm"
)

type OrderService interface {
	CreateOrder(order *models.Order) error
	GetOrders(userID uint) ([]models.Order, error)
	GetOrder(userID, id uint) (*models.Order, error)
	UpdateOrderStatus(userID, orderID uint, status string) error
	CancelOrder(userID, orderID uint) error
	DeleteOrder(userID, orderID uint) error
	GetOrdersByStatus(userID uint, status string) ([]models.Order, error)
	GetOrderStatistics(userID uint) (*schemas.OrderStatistics, error)
	GetAllOrders(userID uint) ([]models.Order, error)
}

type orderService struct{}

func NewOrderService() OrderService {
	return &orderService{}
}

var (
	ErrOrderNotFound = errors.New("order not found")
)

func (s *orderService) CreateOrder(order *models.Order) error {
	if err := validators.ValidateCreateOrder(order.TableID); err != nil {
		return err
	}

	var table models.Table

	if err := config.DB.
		Where("id = ? AND status = ?", order.TableID, "available").
		First(&table).Error; err != nil {
		return ErrTableNotFound
	}

	if err := config.DB.Create(order).Error; err != nil {
		return err
	}

	return nil
}

func (s *orderService) GetOrders(userID uint) ([]models.Order, error) {
	var orders []models.Order

	err := config.DB.
		Preload("Table").
		Where("user_id = ?", userID).
		Find(&orders).Error

	if err != nil {
		return nil, err
	}

	if len(orders) == 0 {
		return nil, ErrOrderNotFound
	}

	return orders, nil
}

func (s *orderService) GetOrder(userID, id uint) (*models.Order, error) {
	var order models.Order

	err := config.DB.
		Preload("Table").
		Where("user_id = ? AND id = ?", userID, id).
		First(&order).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}

	return &order, nil
}

func (s *orderService) UpdateOrderStatus(userID, orderID uint, status string) error {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	if err := validators.ValidateOrderStatus(status); err != nil {
		return err
	}

	var order models.Order
	if err := config.DB.First(&order, orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrOrderNotFound
		}
		return err
	}

	order.Status = status

	if err := config.DB.Save(&order).Error; err != nil {
		return err
	}

	return nil
}

func (s *orderService) CancelOrder(userID, orderID uint) error {
	var order models.Order

	err := config.DB.
		Where("id = ? AND user_id = ?", orderID, userID).
		First(&order).Error

	if err != nil {
		return ErrOrderNotFound
	}

	if order.Status != "pending" {
		return errors.New("order cannot be cancelled")
	}

	if err := validators.ValidateCancelOrder(&order); err != nil {
		return err
	}

	order.Status = "cancelled"

	return config.DB.Save(&order).Error
}

func (s *orderService) DeleteOrder(userID, orderID uint) error {
	var user models.User

	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	result := config.DB.Delete(&models.Order{}, orderID)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrOrderNotFound
	}

	return nil
}

func (s *orderService) GetOrdersByStatus(userID uint, status string) ([]models.Order, error) {
	var user models.User

	if err := config.DB.First(&user, userID).Error; err != nil {
		return nil, ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return nil, ErrPermissionDenied
	}

	var orders []models.Order

	err := config.DB.
		Preload("Table").
		Where("status = ?", status).
		Find(&orders).Error

	if err != nil {
		return nil, err
	}

	if len(orders) == 0 {
		return nil, ErrOrderNotFound
	}

	return orders, nil
}

func (s *orderService) GetOrderStatistics(userID uint) (*schemas.OrderStatistics, error) {
	var user models.User

	if err := config.DB.First(&user, userID).Error; err != nil {
		return nil, ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return nil, ErrPermissionDenied
	}

	var totalOrders int64
	var pendingOrders int64
	var servedOrders int64
	var totalRevenue float64

	if err := config.DB.Model(&models.Order{}).
		Count(&totalOrders).Error; err != nil {
		return nil, err
	}

	if err := config.DB.Model(&models.Order{}).
		Where("status = ?", "pending").
		Count(&pendingOrders).Error; err != nil {
		return nil, err
	}

	if err := config.DB.Model(&models.Order{}).
		Where("status = ?", "served").
		Count(&servedOrders).Error; err != nil {
		return nil, err
	}

	if err := config.DB.Model(&models.Order{}).
		Where("status = ?", "paid").
		Select("COALESCE(SUM(total_price), 0)").
		Scan(&totalRevenue).Error; err != nil {
		return nil, err
	}

	return &schemas.OrderStatistics{
		TotalOrders:   int32(totalOrders),
		PendingOrders: int32(pendingOrders),
		ServedOrders:  int32(servedOrders),
		TotalRevenue:  totalRevenue,
	}, nil
}

func (s *orderService) GetAllOrders(userID uint) ([]models.Order, error) {
	var user models.User

	if err := config.DB.First(&user, userID).Error; err != nil {
		return nil, ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return nil, ErrPermissionDenied
	}

	var orders []models.Order

	err := config.DB.
		Preload("Table").
		Find(&orders).Error

	if err != nil {
		return nil, err
	}

	if len(orders) == 0 {
		return nil, ErrOrderNotFound
	}

	return orders, nil
}
