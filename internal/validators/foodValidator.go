package validators

import (
	"errors"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/schemas"
	"strings"
)

func ValidateFood(req *models.Food) error {
	if req == nil {
		return errors.New("request is empty")
	}

	if req.CategoryID == 0 {
		return errors.New("category is required")
	}

	if strings.TrimSpace(req.Name) == "" {
		return errors.New("food name is required")
	}

	if len(req.Name) < 2 {
		return errors.New("food name must be at least 2 characters")
	}

	if req.Price <= 0 {
		return errors.New("price must be greater than 0")
	}

	if req.ImageURL != "" && !strings.HasPrefix(req.ImageURL, "http") {
		return errors.New("image url must be valid")
	}

	return nil
}

func ValidateUpdateFood(req *schemas.UpdateFood) error {
	if req == nil {
		return errors.New("request is empty")
	}

	if req.Name != nil {
		if strings.TrimSpace(*req.Name) == "" {
			return errors.New("food name cannot be empty")
		}
	}

	if req.Price != nil {
		if *req.Price <= 0 {
			return errors.New("price must be greater than 0")
		}
	}

	if req.ImagePath != nil {
		if *req.ImagePath != "" && !strings.HasPrefix(*req.ImagePath, "http") {
			return errors.New("invalid image url")
		}
	}

	return nil
}
