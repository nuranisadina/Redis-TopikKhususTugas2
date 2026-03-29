package models

import (
	"errors"
	"net/mail"
	"strings"
)

// CreateUserRequest holds the payload for creating a new user.
type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Validate performs input validation on the create-user request.
func (r *CreateUserRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.TrimSpace(r.Email)

	if r.Name == "" {
		return errors.New("name is required")
	}
	if len(r.Name) < 2 || len(r.Name) > 100 {
		return errors.New("name must be between 2 and 100 characters")
	}
	if r.Email == "" {
		return errors.New("email is required")
	}
	if _, err := mail.ParseAddress(r.Email); err != nil {
		return errors.New("invalid email format")
	}
	return nil
}
