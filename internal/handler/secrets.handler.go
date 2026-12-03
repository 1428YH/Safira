package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"safira/internal/middleware"
	"safira/internal/repository"
	"safira/internal/service"
	"safira/internal/util"
	"safira/internal/validator"
)

func CreateSecretHandler(repo *repository.Repo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, err := util.DecodeJSON[validator.SecretRequest](r)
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

		userID, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			util.Log(util.Error, "failed to get userID from context")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		secret, err := service.CreateSecret(r.Context(), req, userID, repo)
		if err != nil {
			util.Log(util.Error, "failed to create secret: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		response := struct {
			ID  int    `json:"id"`
			Key string `json:"key"`
		}{
			ID:  secret.ID,
			Key: secret.Key,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			util.Log(util.Error, "failed to encode response: %v", err)
		}
	}
}

func GetSecretsHandler(repo *repository.Repo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			util.Log(util.Error, "failed to get userID from context")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		secrets, err := service.GetSecrets(r.Context(), userID, repo)
		if err != nil {
			util.Log(util.Error, "failed to get secrets: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(secrets); err != nil {
			util.Log(util.Error, "failed to encode response: %v", err)
		}
	}
}

func GetSecretHandler(repo *repository.Repo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			util.Log(util.Error, "failed to get userID from context")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		key := r.PathValue("key")

		secret, err := service.GetSecretByKey(r.Context(), userID, key, repo)
		if err != nil {
			util.Log(util.Error, "failed to get secret: %v", err)
			if errors.Is(err, repository.ErrSecretNotFound) {
				http.Error(w, "secret not found", http.StatusNotFound)
				return
			}
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		response := struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		}{
			Key:   key,
			Value: secret,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			util.Log(util.Error, "failed to encode response: %v", err)
		}
	}
}

func DeleteSecretHandler(repo *repository.Repo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			util.Log(util.Error, "failed to get userID from context")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		key := r.PathValue("key")
		err := service.DeleteSecret(r.Context(), userID, key, repo)
		if err != nil {
			util.Log(util.Error, "failed to delete secret: %v", err)
			if errors.Is(err, repository.ErrSecretNotFound) {
				http.Error(w, "secret not found", http.StatusNotFound)
				return
			}
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
