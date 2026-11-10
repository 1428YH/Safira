package router

import (
	"net/http"
	"safira/internal/handler"
)

func Init(mux *http.ServeMux) {
	mux.Handle("GET /healthz", handler.HealthzHandler())
}