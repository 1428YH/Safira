package validate

import (
	"errors"
	"safira/internal/model"
)

func User(u model.User) error {
	if u.Email == "" {
		return errors.New("ERROR_EMAIL_EMPTY")
	}

	if u.Password == ""  {
		return errors.New("ERROR_PASSWORD_EMPTY")
	}

	return nil
}