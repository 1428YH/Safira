package validator

import (
	"errors"
	"net/mail"
	"unicode/utf8"
)

type UserRegister struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserLogin struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func isEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func checkPassword(password string) error {
	if password == "" {
		return errors.New("password is empty")
	}

	u := utf8.RuneCountInString(password)
	if u < 5 || u > 64 {
		return errors.New("password must be between 5 and 64 characters")
	} 

	return nil
}

func (r *UserRegister) Validate() error {
	if !isEmail(r.Email) {
		return errors.New("email invalid")
	}

	err := checkPassword(r.Password) 
	if err != nil {
		return err
	}

	return nil
}

func (l *UserLogin) Validate() error {
	if !isEmail(l.Email) {
		return errors.New("email invalid")
	}

	err := checkPassword(l.Password) 
	if err != nil {
		return err
	}

	return nil
}