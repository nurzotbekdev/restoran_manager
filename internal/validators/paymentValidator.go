package validators

import (
	"errors"
	"restaurant_manager/internal/models"
	"strings"
)

func ValidatePaymentMethod(method string) error {
	method = strings.ToLower(strings.TrimSpace(method))

	validMethods := map[string]bool{
		"cash":   true,
		"card":   true,
		"click":  true,
		"payme":  true,
		"stripe": true,
	}

	if !validMethods[method] {
		return errors.New("invalid payment method")
	}

	return nil
}

func ValidateConfirmPayment(payment *models.Payment) error {
	if payment == nil {
		return errors.New("payment not found")
	}

	if payment.Status != "pending" {
		return errors.New("payment already processed")
	}

	return nil
}

func ValidateCancelPayment(payment *models.Payment) error {
	if payment == nil {
		return errors.New("payment not found")
	}

	if payment.Status != "pending" {
		return errors.New("payment already processed")
	}

	return nil
}

func ValidateRefundPayment(payment *models.Payment) error {
	if payment == nil {
		return errors.New("payment not found")
	}

	if payment.Status != "paid" {
		return errors.New("only paid payments can be refunded")
	}

	return nil
}
