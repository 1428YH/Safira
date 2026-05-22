package argon

import (
	"fmt"

	"github.com/alexedwards/argon2id"
)

func HashPassword(password string) (string,error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %v", err)
	}

	return hash, nil
}