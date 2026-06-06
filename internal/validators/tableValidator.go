package validators

import (
	"errors"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/schemas"
)

func ValidateTable(req *models.Table) error {
	if req.Number <= 0 {
		return errors.New("table number must be greater than 0")
	}

	if req.Capacity <= 0 {
		return errors.New("table capacity must be greater than 0")
	}

	return nil
}

func ValidateUpdateTable(req *schemas.UpdateTable) error {
	if req == nil {
		return errors.New("request is empty")
	}

	if req.Number != nil {
		if *req.Number <= 0 {
			return errors.New("table number must be greater than 0")
		}
	}

	if req.Capacity != nil {
		if *req.Capacity <= 0 {
			return errors.New("table capacity must be greater than 0")
		}
	}

	if req.Status != nil {
		validStatuses := map[string]bool{
			"available": true,
			"occupied":  true,
			"reserved":  true,
		}

		if *req.Status != "" && !validStatuses[*req.Status] {
			return errors.New("invalid table status")
		}
	}

	return nil
}
