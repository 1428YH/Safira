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

func LoginUser(repo *repository.Repo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, err := util.DecodeJSON[validator.UserLogin](r)
		if err != nil {
			util.Log(util.Error, "failed to decode: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		err = req.Validate()
		if err != nil {
			util.Log(util.Error, "invalid json: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		token, err := service.LoginServiceUser(r.Context(), req, repo)
		if err != nil {
			util.Log(util.Error, "failed to login user: %v", err)
			status := http.StatusInternalServerError
			message := "internal server error"
			if errors.Is(err, service.ErrInvalidCredentials) {
				status = http.StatusUnauthorized
				message = "invalid credentials"
			}
			http.Error(w, message, status)
			return
		}

		response := struct {
			Token string `json:"token"`
 		} {
			Token: token,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			util.Log(util.Error, "failed to encode response: %v", err)
		}
	}
}
