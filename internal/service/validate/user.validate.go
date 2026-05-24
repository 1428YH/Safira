package validate

import (
	"errors"
	"safira/internal/model"

	"github.com/asaskevich/govalidator/v12"
)

func User(u *model.User) error {
	if u.Email == "" {
		return errors.New("ERROR_EMAIL_EMPTY")
	}

	if u.Password == ""  {
		return errors.New("ERROR_PASSWORD_EMPTY")
	}

	if govalidator.IsEmail(u.Email) == false {
		return errors.New("INVALID_EMAIL")
	}

	return nil
}