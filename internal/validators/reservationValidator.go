package validators

import (
	"errors"
	"restaurant_manager/internal/models"
	"time"
)

func ValidateReservation(req *models.Reservation) error {
	if req == nil {
		return errors.New("request is empty")
	}

	if req.GuestsCount <= 0 {
		return errors.New("guests must be greater than 0")
	}

	if req.GuestsCount > 20 {
		return errors.New("too many guests for one table")
	}

	if req.ReservedAt.IsZero() {
		return errors.New("reservation time is required")
	}

	if req.ReservedAt.Before(time.Now()) {
		return errors.New("reservation time must be in future")
	}

	return nil
}

func ValidateConfirmReservation(res *models.Reservation) error {
	if res == nil {
		return errors.New("reservation not found")
	}

	if res.Status != "pending" {
		return errors.New("reservation is not pending")
	}

	return nil
}

func ValidateCancelReservation(res *models.Reservation) error {
	if res == nil {
		return errors.New("reservation not found")
	}

	if res.Status == "cancelled" {
		return errors.New("reservation already cancelled")
	}

	return nil
}

func ValidateExtendReservation(res *models.Reservation, newTime time.Time) error {

	if res == nil {
		return errors.New("reservation not found")
	}

	if res.Status != "confirmed" {
		return errors.New("reservation must be confirmed")
	}

	if newTime.IsZero() {
		return errors.New("new time is required")
	}

	if newTime.Before(time.Now()) {
		return errors.New("new time must be in future")
	}

	return nil
}

func ValidateReservationStatus(reservation *models.Reservation, status string) error {
	if reservation == nil {
		return errors.New("reservation not found")
	}

	validStatuses := map[string]bool{
		"pending":   true,
		"confirmed": true,
		"cancelled": true,
	}

	if !validStatuses[status] {
		return errors.New("invalid reservation status")
	}

	if reservation.Status == status {
		return errors.New("reservation already has this status")
	}

	return nil
}
