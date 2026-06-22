package argon

import (
	"fmt"

	"github.com/alexedwards/argon2id"
)

func CheckMatch(password string, hash string) error {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return fmt.Errorf("password verification failed: %w", err)
	}

	if !match {
		return fmt.Errorf("incorrect password")
	}

	return nil
}