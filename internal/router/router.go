package router

import (
	"net/http"
	"safira/internal/handler"
	"safira/internal/repository"
)

func Init(mux *http.ServeMux, repo *repository.Repo) {
	mux.Handle("GET /healthz", handler.HealthzHandler())
}