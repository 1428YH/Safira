package util

import (
	"encoding/json"
	"fmt"
	"net/http"
	"safira/internal/model"
	"safira/internal/service/validate"
)

func UserDecoderAndValidator(r *http.Request) (*model.User, error) {
	var user model.User
	err := json.NewDecoder(r.Body).Decode(&user) 
	if err != nil {
		return nil, fmt.Errorf("Failed to decode: %v", err )
	}

	err = validate.User(&user)
	if err != nil {
		return nil,  fmt.Errorf("invalid json: %v", err)
	}

	return &user, nil
}