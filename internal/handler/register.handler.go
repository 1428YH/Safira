package handler

import (
	"errors"
	"fmt"
	"net/http"
	"safira/internal/repository"
	"safira/pkg/argon"
	"safira/util"
)

func HandlerRegisterUser(repo *repository.Repo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := util.UserDecoderAndValidator(r)
		if err != nil {
			http.Error(w, fmt.Sprintf("❌ failed decoding or validating: %v", err), http.StatusInternalServerError)
			return 
		} 

		password, err := argon.HashPassword(user.Password)
		if err != nil {
			http.Error(w, fmt.Sprintf("❌ failed cashing %v", err), http.StatusInternalServerError)
			return 
		}
		user.Password = password

		err = repo.CreateUser(*user, r.Context())
		if errors.Is(err, errors.ErrUnsupported) {
			http.Error(w, "❌ This user already exists", http.StatusConflict)
		}
		if err != nil {
			http.Error(w, fmt.Sprintf("❌ failed request to db: %v", err), http.StatusBadRequest)
			return 
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
	}
}