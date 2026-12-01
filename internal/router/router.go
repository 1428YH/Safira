package router

import (
	"net/http"
	"safira/internal/handler"
	"safira/internal/repository"
)

func Init(mux *http.ServeMux, repo *repository.Repo) {
	mux.Handle("GET /healthz", handler.HealthzHandler())

	// auth
	authMux := http.NewServeMux()
	{
		authMux.Handle("POST /register", handler.RegisterUserHandler(repo))
		authMux.Handle("POST /login", handler.LoginUser(repo))
	}
	mux.Handle("/auth/", http.StripPrefix("/auth", authMux))

	// secret
	secretMux := http.NewServeMux()
	{
		secretMux.Handle("POST /create", handler.CreateSecretHandler(repo))
		secretMux.Handle("GET /list", handler.GetSecretsHandler(repo))
	}
	mux.Handle("/secrets/", http.StripPrefix("/secrets", secretMux))
}