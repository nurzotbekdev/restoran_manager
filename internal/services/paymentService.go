package services

import (
	"errors"
	"restaurant_manager/config"
	"restaurant_manager/internal/helper"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/schemas"
	"restaurant_manager/internal/validators"
)

type PaymentService interface {
	CreatePayment(userID, orderID uint, method string) error
	GetMyPayment(userID, paymentID uint) (*models.Payment, error)
	GetMyPayments(userID uint) ([]models.Payment, error)
	ConfirmPayment(userID uint, paymentID uint) error
	CancelPayment(userID uint, paymentID uint) error
	GetPaymentsByOrder(userID uint, orderID uint) ([]models.Payment, error)
	GetPaymentStats(userID uint) (*schemas.PaymentStats, error)
	RefundPayment(userID uint, paymentID uint) error
}

type paymentService struct{}

func NewPaymentService() PaymentService {
	return &paymentService{}
}

var (
	ErrPaymentNotFound  = errors.New("payment not found")
	ErrInvalidMethod    = errors.New("invalid payment method")
	ErrPaymentProcessed = errors.New("payment already processed")
	ErrPaymentNotPaid   = errors.New("payment is not paid")
)

func (s *paymentService) CreatePayment(userID, orderID uint, method string) error {
	var order models.Order

	if err := config.DB.
		Where("id = ? AND user_id = ?", orderID, userID).
		First(&order).Error; err != nil {
		return ErrOrderNotFound
	}

	if err := validators.ValidatePaymentMethod(method); err != nil {
		return err
	}

	payment := models.Payment{
		OrderID: order.ID,
		Amount:  order.TotalPrice,
		Method:  method,
		Status:  "pending",
	}

	return config.DB.Create(&payment).Error
}

func (s *paymentService) GetMyPayment(userID, paymentID uint) (*models.Payment, error) {
	var payment models.Payment

	err := config.DB.
		Joins("JOIN orders ON orders.id = payments.order_id").
		Where("payments.id = ? AND orders.user_id = ?", paymentID, userID).
		First(&payment).Error

	if err != nil {
		return nil, ErrPaymentNotFound
	}

	return &payment, nil
}

func (s *paymentService) GetMyPayments(userID uint) ([]models.Payment, error) {
	var payments []models.Payment

	err := config.DB.
		Joins("JOIN orders ON orders.id = payments.order_id").
		Where("orders.user_id = ?", userID).
		Find(&payments).Error

	return payments, err
}

func (s *paymentService) ConfirmPayment(userID uint, paymentID uint) error {
	var user models.User

	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	var payment models.Payment

	if err := config.DB.
		First(&payment, paymentID).Error; err != nil {
		return ErrPaymentNotFound
	}

	if payment.Status != "pending" {
		return ErrPaymentProcessed
	}

	if err := validators.ValidateConfirmPayment(&payment); err != nil {
		return err
	}

	return config.DB.
		Model(&payment).
		Update("status", "paid").Error
}

func (s *paymentService) CancelPayment(userID uint, paymentID uint) error {
	var user models.User

	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	var payment models.Payment

	if err := config.DB.
		First(&payment, paymentID).Error; err != nil {
		return ErrPaymentNotFound
	}

	if payment.Status != "pending" {
		return ErrPaymentProcessed
	}

	if err := validators.ValidateCancelPayment(&payment); err != nil {
		return err
	}

	return config.DB.
		Model(&payment).
		Update("status", "cancelled").Error
}

func (s *paymentService) GetPaymentsByOrder(userID uint, orderID uint) ([]models.Payment, error) {
	var payments []models.Payment

	err := config.DB.
		Joins("JOIN orders ON orders.id = payments.order_id").
		Where("payments.order_id = ? AND orders.user_id = ?", orderID, userID).
		Find(&payments).Error

	if err != nil {
		return nil, err
	}

	return payments, nil
}

func (s *paymentService) GetPaymentStats(userID uint) (*schemas.PaymentStats, error) {
	var stats schemas.PaymentStats

	config.DB.
		Model(&models.Payment{}).
		Joins("JOIN orders ON orders.id = payments.order_id").
		Where("orders.user_id = ?", userID).
		Count((*int64)(&stats.TotalPayments))

	config.DB.
		Model(&models.Payment{}).
		Joins("JOIN orders ON orders.id = payments.order_id").
		Where(
			"orders.user_id = ? AND payments.status = ?",
			userID,
			"paid",
		).
		Count((*int64)(&stats.SuccessPayments))

	config.DB.
		Model(&models.Payment{}).
		Joins("JOIN orders ON orders.id = payments.order_id").
		Where(
			"orders.user_id = ? AND payments.status = ?",
			userID,
			"cancelled",
		).
		Count((*int64)(&stats.FailedPayments))

	config.DB.
		Model(&models.Payment{}).
		Joins("JOIN orders ON orders.id = payments.order_id").
		Where(
			"orders.user_id = ? AND payments.status = ?",
			userID,
			"paid",
		).
		Select("COALESCE(SUM(payments.amount),0)").
		Scan(&stats.TotalIncome)

	return &stats, nil
}

func (s *paymentService) RefundPayment(userID uint, paymentID uint) error {
	var user models.User

	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	var payment models.Payment

	if err := config.DB.
		First(&payment, paymentID).Error; err != nil {
		return ErrPaymentNotFound
	}

	if payment.Status != "paid" {
		return ErrPaymentNotPaid
	}

	if err := validators.ValidateRefundPayment(&payment); err != nil {
		return err
	}

	return config.DB.
		Model(&payment).
		Update("status", "refunded").Error
}
