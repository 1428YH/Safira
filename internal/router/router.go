package router

import (
	"net/http"
	"safira/internal/handler"
	"safira/internal/middleware"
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
		secretMux.Handle("POST /create", middleware.AuthMiddleware(handler.CreateSecretHandler(repo)))
		secretMux.Handle("GET /list", middleware.AuthMiddleware(handler.GetSecretsHandler(repo)))
		secretMux.Handle("GET /get/{key}", middleware.AuthMiddleware(handler.GetSecretHandler(repo)))
		secretMux.Handle("DELETE /delete/{key}", middleware.AuthMiddleware(handler.DeleteSecretHandler(repo)))
	}
	mux.Handle("/secrets/", http.StripPrefix("/secrets", secretMux))
}