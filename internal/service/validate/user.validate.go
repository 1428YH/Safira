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

func checkMail(email string) error {
	if !govalidator.IsEmail(email) {
		return errors.New("Invalid email")
	}

	return nil
}

func (r *RegisterRequest) Validate() error {
	err := checkMail(r.Email)
	if err != nil {
		return fmt.Errorf("failed to check error: %w", err)
	}

	if r.Password == "" {
		return fmt.Errorf("Password is empty")
	}

	if utf8.RuneCountInString(r.Password) <= 8 {
		return fmt.Errorf("password must be at least 9 characters long")
	}

	return nil
}

func (l *LoginRequest) Validate() error {
	err := checkMail(l.Email)
	if err != nil {
		return fmt.Errorf("failed to check error: %w", err)
	}

	if l.Password == "" {
		return fmt.Errorf("Password is empty")
	}

	if utf8.RuneCountInString(l.Password) <= 8 {
		return fmt.Errorf("password must be at least 9 characters long")
	}

	return nil
}