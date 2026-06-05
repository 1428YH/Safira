package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"safira/internal/model"
	"safira/internal/repository"
	"safira/internal/service/validate"
	"safira/pkg/argon"
)

func HandlerRegisterUser(repo *repository.Repo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var user *model.User
		err := json.NewDecoder(r.Body).Decode(&user)
		if err != nil {
			http.Error(w, fmt.Sprintf("❌ invalid request %v", err), http.StatusBadRequest)
			return 
		}

		err = validate.User(user)
		if err != nil {
			http.Error(w, fmt.Sprintf("❌ invalid json %v", err), http.StatusBadRequest)
			return 
		}

		password, err := argon.HashPassword(user.Password)
		if err != nil {
			http.Error(w, fmt.Sprintf("❌ failed cashing %v", err), http.StatusBadRequest)
			return 
		}
		user.Password = password

		err = repo.CreateUser(*user, r.Context())

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
	}
}