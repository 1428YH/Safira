package validator

import "errors"

type SecretRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func (s *SecretRequest) Validate() error {
	if s.Key == "" {
		return errors.New("key is empty")
	}

	if s.Value == "" {
		return errors.New("value is empty")
	}

	return nil
}
