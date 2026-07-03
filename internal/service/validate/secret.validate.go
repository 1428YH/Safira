package validate

import (
	"errors"
	"fmt"
)

type SecretsRequests struct {
	Key string `json:"key"`
	Value string `json:"value"`
}

func checKeyAndVaue(key, value string) error {
	if key == "" {
		return errors.New("key is empty")
	}

	if value == "" {
		return errors.New("value is empty")
	}

	return nil
}

func (s *SecretsRequests) Validate() error{
	err := checKeyAndVaue(s.Key, s.Value)
	if err != nil {
		return fmt.Errorf("failed to check key and value: %s", err)
	}

	return nil
}