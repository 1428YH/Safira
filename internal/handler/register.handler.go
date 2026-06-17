package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"safira/internal/model"
	"safira/internal/repository"
)

func HandlerRegisterUser(repo *repository.Repo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var user *model.RegisterRequest 

		err := json.NewDecoder(r.Body).Decode(&user)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to decoding: %v", err), http.StatusInternalServerError)
			return 
		}

		//err =  

		


		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
	}
}