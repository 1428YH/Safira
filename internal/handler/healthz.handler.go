package handler

import (
	"encoding/json"
	"net/http"
	"safira/internal/util"
)

func HealthzHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(map[string]string{"status": "OK"}); err != nil {
			util.Log(util.Error, "failed to encode response: %v", err)
		}
	}
}