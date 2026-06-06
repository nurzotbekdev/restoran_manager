package services

import (
	"errors"
	"restaurant_manager/config"
	"restaurant_manager/internal/helper"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/schemas"
	"restaurant_manager/internal/validators"
)

type TableService interface {
	CreateTable(userID uint, table *models.Table) error
	GetTables(userID uint) ([]models.Table, error)
	GetAvailableTables() ([]models.Table, error)
	UpdateTable(userID, id uint, data schemas.UpdateTable) error
	DeleteTable(userID, id uint) error
}

type tableService struct{}

func NewTableService() TableService {
	return &tableService{}
}

var (
	ErrTableNumberAlredyExists = errors.New("table number already exists")
	ErrTableNotFound           = errors.New("table not found")
)

func (s *tableService) CreateTable(userID uint, table *models.Table) error {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	var existingTable models.Table
	if err := config.DB.Where("number = ?", table.Number).First(&existingTable).Error; err == nil {
		return ErrTableNumberAlredyExists
	}

	if err := validators.ValidateTable(table); err != nil {
		return err
	}

	if err := config.DB.Create(table).Error; err != nil {
		return err
	}

	return nil
}

func (s *tableService) GetTables(userID uint) ([]models.Table, error) {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return nil, ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return nil, ErrPermissionDenied
	}

	var tables []models.Table
	if err := config.DB.Find(&tables).Error; err != nil {
		return nil, err
	}

	return tables, nil
}

func (s *tableService) GetAvailableTables() ([]models.Table, error) {
	var tables []models.Table

	if err := config.DB.
		Where("status = ?", "available").
		Find(&tables).Error; err != nil {
		return nil, err
	}

	return tables, nil
}

func (s *tableService) UpdateTable(userID, Id uint, data schemas.UpdateTable) error {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	var table models.Table
	if err := config.DB.First(&table, Id).Error; err != nil {
		return ErrTableNotFound
	}

	if err := validators.ValidateUpdateTable(&data); err != nil {
		return err
	}

	if data.Number != nil {
		var existingTable models.Table

		if err := config.DB.
			Where("number = ? AND id != ?", *data.Number, Id).
			First(&existingTable).Error; err == nil {
			return ErrTableNumberAlredyExists
		}

		table.Number = *data.Number
	}

	if data.Capacity != nil {
		table.Capacity = *data.Capacity
	}

	if data.Status != nil {
		table.Status = *data.Status
	}

	if err := config.DB.Save(&table).Error; err != nil {
		return err
	}

	return nil
}

func (s *tableService) DeleteTable(userID, Id uint) error {
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		return ErrUserNotFound
	}

	if !helper.IsAdminOrManager(user.Role) {
		return ErrPermissionDenied
	}

	var table models.Table
	if err := config.DB.First(&table, Id).Error; err != nil {
		return ErrTableNotFound
	}

	if err := config.DB.Delete(&table).Error; err != nil {
		return err
	}

	return nil
}
