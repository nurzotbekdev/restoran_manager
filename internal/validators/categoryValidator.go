package validators

import (
	"errors"
	"strings"
)

func ValidateCategory(name string) error {
	category_name := strings.TrimSpace(name)
	if category_name == "" {
		return errors.New("Name is required")
	}
	if len(category_name) < 3 {
		return errors.New("Name must be at least 3 characters")
	}

	return nil
}
