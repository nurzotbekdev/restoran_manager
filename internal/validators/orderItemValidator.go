package validators

import (
	"errors"
	"restaurant_manager/internal/models"
)

func ValidateOrderItem(item *models.OrderItem) error {
	if item == nil {
		return errors.New("order item is empty")
	}

	if item.OrderID == 0 {
		return errors.New("order id is required")
	}

	if item.FoodID == 0 {
		return errors.New("food id is required")
	}

	if item.Quantity <= 0 {
		return errors.New("quantity must be greater than 0")
	}

	if item.Quantity > 50 {
		return errors.New("quantity too large")
	}

	if item.Price < 0 {
		return errors.New("price cannot be negative")
	}

	return nil
}

func ValidateUpdateOrderItem(quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be greater than 0")
	}

	if quantity > 50 {
		return errors.New("quantity too large")
	}

	return nil
}
