package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func DecodeJSON[T any](r *http.Request) (T, error) {
	var dst T
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(&dst)
	if err != nil {
		return dst, fmt.Errorf("invalid json: %v", err)
	}

	return dst, nil
}