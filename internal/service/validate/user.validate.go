package validate

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/asaskevich/govalidator/v12"
)

type Validator interface {
    Validate() error
}

type RegisterRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

func checkPasswordAndEmail(password, email string) error {
	// check password
	if password == "" {
		return errors.New("password is empty")
	}
	if utf8.RuneCountInString(password) <= 9 {
		return errors.New("maximum number of characters is 8")
	}

	// check mail 
	if !govalidator.IsEmail(email) {
		return errors.New("invalid email")
	}

	return nil
}

// Register
func (r *RegisterRequest) Validate() error {
	err := checkPasswordAndEmail(r.Password, r.Email)
	if err != nil {
		return fmt.Errorf("failed to check password and emaild: %w", err)
	}

	return nil
}

// Login
func (l *LoginRequest) Validate() error {
    err := checkPasswordAndEmail(l.Password, l.Email)
	if err != nil {
		return fmt.Errorf("failed to check password and email: %w", err)
	}

	return nil
}