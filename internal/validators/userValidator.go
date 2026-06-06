package validators

import (
	"errors"
	"regexp"
	"restaurant_manager/internal/helper"
	"restaurant_manager/internal/models"
	"restaurant_manager/internal/schemas"
	"strings"
)

func ValidateRegister(req *models.User) error {
	if req == nil {
		return errors.New("Request is empty")
	}

	switch {
	case strings.TrimSpace(req.Name) == "":
		return errors.New("Name is required")
	case len(req.Name) < 3:
		return errors.New("Name must be at least 3 characters")

	case strings.TrimSpace(req.Surname) == "":
		return errors.New("Surname is required")
	case len(req.Surname) < 3:
		return errors.New("Surname must be at least 3 characters")

	case strings.TrimSpace(req.Email) == "":
		return errors.New("Email is required")
	case !regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`).MatchString(req.Email):
		return errors.New("Invalid email format")

	case strings.TrimSpace(req.Password) == "":
		return errors.New("Password is required")
	case len(req.Password) < 6:
		return errors.New("Password must be at least 6 characters")
	case !helper.HasNumber(req.Password):
		return errors.New("Password must contain at least 1 number")
	case !helper.HasUpper(req.Password):
		return errors.New("Password must contain at least 1 uppercase letter")
	}

	return nil
}

func ValidateLogin(email, password string) error {
	switch {
	case strings.TrimSpace(email) == "":
		return errors.New("Email is required")
	case !regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`).MatchString(email):
		return errors.New("Invalid email format")

	case strings.TrimSpace(password) == "":
		return errors.New("Password is required")
	case len(password) < 6:
		return errors.New("Password must be at least 6 characters")
	case !helper.HasNumber(password):
		return errors.New("Password must contain at least 1 number")
	case !helper.HasUpper(password):
		return errors.New("Password must contain at least 1 uppercase letter")
	}

	return nil
}

func ValidateUpdateProfile(req *schemas.UserUpdate) error {
	if req == nil {
		return errors.New("request is empty")
	}

	if req.Name != nil {
		switch {
		case strings.TrimSpace(*req.Name) == "":
			return errors.New("name is required")
		case len(*req.Name) < 3:
			return errors.New("name must be at least 3 characters")
		}
	}

	if req.Surname != nil {
		switch {
		case strings.TrimSpace(*req.Surname) == "":
			return errors.New("surname is required")
		case len(*req.Surname) < 3:
			return errors.New("surname must be at least 3 characters")
		}
	}

	if req.Email != nil {
		switch {
		case strings.TrimSpace(*req.Email) == "":
			return errors.New("email is required")
		case !regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`).MatchString(*req.Email):
			return errors.New("invalid email format")
		}
	}

	if req.Password != nil {
		switch {
		case strings.TrimSpace(*req.Password) == "":
			return errors.New("password is required")
		case len(*req.Password) < 6:
			return errors.New("password must be at least 6 characters")
		case !helper.HasNumber(*req.Password):
			return errors.New("password must contain at least 1 number")
		case !helper.HasUpper(*req.Password):
			return errors.New("password must contain at least 1 uppercase letter")
		}
	}

	return nil
}

func ValidateRole(role string) error {
	validRoles := map[string]bool{
		"admin":    true,
		"manager":  true,
		"customer": true,
	}

	if !validRoles[role] {
		return errors.New("invalid role")
	}

	return nil
}
