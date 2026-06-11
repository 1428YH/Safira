package handler

import (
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
			http.Error(w, fmt.Sprintf("❌ Invalid request: %v", err), http.StatusBadRequest)
			return 
		} 

		password, err := argon.HashPassword(user.Password)
		if err != nil {
			http.Error(w, fmt.Sprintf("❌ failed cashing %v", err), http.StatusBadRequest)
			return 
		}
		user.Password = password

		err = repo.CreateUser(*user, r.Context())
		if err != nil {
			http.Error(w, fmt.Sprintf("❌ failed request to db: %v", err), http.StatusBadRequest)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
	}
}