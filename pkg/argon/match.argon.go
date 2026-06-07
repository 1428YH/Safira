package argon

import (
	"fmt"

	"github.com/alexedwards/argon2id"
)

func CheckMatch(password string, hash string) error {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return fmt.Errorf("Failed to compare: %v", err)
	}

	if match == false {
		return fmt.Errorf("Incorrect password")
	}

	return nil
}