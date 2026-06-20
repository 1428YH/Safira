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
		var req validate.RegisterRequest

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to decoding: %v", err), http.StatusInternalServerError)
			return 
		}

		err = req.Validate(); 
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid json: %v", err), http.StatusBadRequest)
			return 
		}

		hash, err := argon.HashPassword(req.Password) 
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to hashing password: %v", err), http.StatusInternalServerError)
			return 
		}

		user := model.User{
			Email: req.Email,
			PasswordHash: hash,
		}

		err = repo.CreateUserRepo(user, r.Context())
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to request DB: %v", err), http.StatusBadRequest)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
	}
}