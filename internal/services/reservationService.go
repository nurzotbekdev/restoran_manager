package services

import (
	"errors"
	"restaurant_manager/config"
	"restaurant_manager/internal/helper"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/schemas"
	"restaurant_manager/internal/validators"
	"time"
)

type ReservationService interface {
	CreateReservation(userID, tableID uint, guests int, reservedAt time.Time) error
	GetReservations(userID uint) ([]models.Reservation, error)
	GetReservation(userID, id uint) (*models.Reservation, error)
	UpdateReservationStatus(adminID, reservationID uint, status string) error
	ConfirmReservation(adminID, id uint) error
	CancelReservation(userID, id uint) error
	DeleteReservation(adminID, id uint) error
	GetReservationsByUser(adminID, userID uint) ([]models.Reservation, error)
	ExtendReservation(userID, id uint, newTime time.Time) error
	GetReservationStats(adminID uint) (*schemas.ReservationStats, error)
}

type reservationService struct{}

func NewReservationService() ReservationService {
	return &reservationService{}
}

var (
	ErrReservationNotFound   = errors.New("reservation not found")
	ErrTableNotAvailable     = errors.New("table not available")
	ErrReservationNotPending = errors.New("reservation not pending")
	ErrInvalidStatus         = errors.New("invalid status")
)

func (s *reservationService) CreateReservation(userID, tableID uint, guests int, reservedAt time.Time) error {
	var table models.Table
	if err := config.DB.First(&table, tableID).Error; err != nil {
		return ErrTableNotFound
	}

	if table.Status != "available" {
		return ErrTableNotAvailable
	}

	reservation := models.Reservation{
		UserID:      userID,
		TableID:     tableID,
		GuestsCount: guests,
		ReservedAt:  reservedAt,
		Status:      "pending",
	}

	if err := validators.ValidateReservation(&reservation); err != nil {
		return err
	}

	return config.DB.Create(&reservation).Error
}

func (s *reservationService) GetReservations(userID uint) ([]models.Reservation, error) {
	var res []models.Reservation

	err := config.DB.
		Where("user_id = ?", userID).
		Find(&res).Error

	return res, err
}

func (s *reservationService) GetReservation(userID, id uint) (*models.Reservation, error) {
	var res models.Reservation

	err := config.DB.
		Where("id = ? AND user_id = ?", id, userID).
		First(&res).Error

	if err != nil {
		return nil, ErrReservationNotFound
	}

	return &res, nil
}

func (s *reservationService) UpdateReservationStatus(adminID, reservationID uint, status string) error {

	var admin models.User

	if err := config.DB.First(&admin, adminID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(admin.Role) {
		return ErrPermissionDenied
	}

	var reservation models.Reservation

	if err := config.DB.
		First(&reservation, reservationID).Error; err != nil {
		return ErrReservationNotFound
	}

	if err := validators.ValidateReservationStatus(&reservation, status); err != nil {
		return err
	}

	return config.DB.
		Model(&reservation).
		Update("status", status).Error
}

func (s *reservationService) ConfirmReservation(adminID, id uint) error {
	var admin models.User
	config.DB.First(&admin, adminID)

	if !helper.IsAdminOrManager(admin.Role) {
		return ErrPermissionDenied
	}

	var res models.Reservation
	if err := config.DB.First(&res, id).Error; err != nil {
		return ErrReservationNotFound
	}

	if res.Status != "pending" {
		return ErrReservationNotPending
	}

	if err := validators.ValidateConfirmReservation(&res); err != nil {
		return err
	}

	return config.DB.Model(&res).Update("status", "confirmed").Error
}

func (s *reservationService) CancelReservation(userID, id uint) error {
	var res models.Reservation
	if err := config.DB.First(&res, id).Error; err != nil {
		return ErrReservationNotFound
	}

	var user models.User
	config.DB.First(&user, userID)

	if res.UserID != userID && !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	if err := validators.ValidateCancelReservation(&res); err != nil {
		return err
	}

	return config.DB.Model(&res).Update("status", "cancelled").Error
}

func (s *reservationService) DeleteReservation(adminID, id uint) error {
	var admin models.User
	config.DB.First(&admin, adminID)

	if admin.Role != "admin" {
		return ErrPermissionDenied
	}

	return config.DB.Delete(&models.Reservation{}, id).Error
}

func (s *reservationService) GetReservationsByUser(adminID, userID uint) ([]models.Reservation, error) {
	var admin models.User

	if err := config.DB.First(&admin, adminID).Error; err != nil {
		return nil, ErrUserNotFound
	}

	if !helper.IsAdminOrManager(admin.Role) {
		return nil, ErrPermissionDenied
	}

	var reservations []models.Reservation

	if err := config.DB.
		Where("user_id = ?", userID).
		Find(&reservations).Error; err != nil {
		return nil, err
	}

	return reservations, nil
}

func (s *reservationService) ExtendReservation(userID, id uint, newTime time.Time) error {
	var res models.Reservation
	if err := config.DB.First(&res, id).Error; err != nil {
		return ErrReservationNotFound
	}

	if res.UserID != userID {
		return ErrPermissionDenied
	}

	if res.Status != "confirmed" {
		return ErrInvalidStatus
	}

	if err := validators.ValidateExtendReservation(&res, newTime); err != nil {
		return err
	}

	return config.DB.Model(&res).Update("reserved_at", newTime).Error
}

func (s *reservationService) GetReservationStats(adminID uint) (*schemas.ReservationStats, error) {
	var admin models.User
	config.DB.First(&admin, adminID)

	if !helper.IsAdminOrManager(admin.Role) {
		return nil, ErrPermissionDenied
	}

	var stats schemas.ReservationStats

	config.DB.Model(&models.Reservation{}).Count(&stats.TotalReservations)

	config.DB.Model(&models.Reservation{}).
		Where("status = ?", "pending").
		Count(&stats.Pending)

	config.DB.Model(&models.Reservation{}).
		Where("status = ?", "confirmed").
		Count(&stats.Confirmed)

	config.DB.Model(&models.Reservation{}).
		Where("status = ?", "cancelled").
		Count(&stats.Cancelled)

	return &stats, nil
}
