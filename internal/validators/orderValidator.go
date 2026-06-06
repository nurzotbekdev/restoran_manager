package validators

import (
	"errors"
	"restaurant_manager/internal/models"
)

func ValidateCreateOrder(tableID uint) error {
	if tableID == 0 {
		return errors.New("table id is required")
	}

	return nil
}

func ValidateOrderStatus(status string) error {
	valid := map[string]bool{
		"pending":   true,
		"paid":      true,
		"served":    true,
		"cancelled": true,
	}

	if !valid[status] {
		return errors.New("invalid order status")
	}

	return nil
}

func ValidateCancelOrder(order *models.Order) error {
	if order == nil {
		return errors.New("order not found")
	}

	if order.Status != "pending" {
		return errors.New("only pending orders can be cancelled")
	}

	return nil
}
