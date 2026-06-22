package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"safira/internal/repository"
	"safira/internal/service/validate"
	"safira/pkg/argon"
	"safira/pkg/jwt"
)


func HandlerLoginUser(repo *repository.Repo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req validate.LoginRequest
		
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to decoding: %v", err), http.StatusInternalServerError)
			return 
		}

		err = req.Validate()
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid json: %v", err), http.StatusBadRequest)
			return 
		}

		user, err := repo.GetUserRepo(req.Email, r.Context())
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to request DB: %v", err), http.StatusBadRequest)
			return 
		}
		if user.ID == 0 {
			http.Error(w, "invalid email or password", http.StatusUnauthorized)
			return
		}

		err = argon.CheckMatch(req.Password, user.PasswordHash)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to check password or invalid password: %v", err), http.StatusInternalServerError)
			return 
		}

		token, err := jwt.GenerateToken(user.ID)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to generate token: %v", err), http.StatusInternalServerError)
			return 
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"token": token})

	}
}