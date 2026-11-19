package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"safira/internal/repository"
	"safira/internal/service"
	"safira/internal/util"
	"safira/internal/validator"
)

func RegisterUserHandler(repo *repository.Repo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, err := util.DecodeJSON[validator.UserRegister](r)
		if err != nil {
			util.Log(util.Error, "failed to decode: %v", err)
			http.Error(w, "internal server error", http.StatusBadRequest)
			return 
		}

		err = req.Validate()
		if err != nil {
			util.Log(util.Error, "invalid json: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return 
		}

		user, err := service.RegisterServiceUser(r.Context(),req, repo)
		if err != nil {
			util.Log(util.Error, "failed to register user: %v", err)
			status := http.StatusInternalServerError
			if errors.Is(err, service.ErrUserAlreadyExists) {
				status = http.StatusConflict
			}
			http.Error(w, "internal server error", status)
			return 
		}
		
		response := struct {
			ID int `json:"id"`
			Email string `json:"email"`
		} {
			user.ID,
			user.Email,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			util.Log(util.Error, "failed to encode response: %v", err)
		}
	}
}