package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"safira/internal/model"
)

func HandlerRegisterUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var user model.User
		err := json.NewDecoder(r.Body).Decode(&user)
		if err != nil {
			http.Error(w, fmt.Sprintf(""))
		}
	}
}