package middleware

import (
	"fmt"
	"net/http"
	"safira/pkg/jwt"
	"strings"
)

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, fmt.Sprintln("token is empty"), http.StatusUnauthorized)
			return 
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			http.Error(w, "invalid authorization header format", http.StatusUnauthorized)
			return 
		}

		token, err := jwt.ParseToken(tokenString)
		if err != nil || !token.Valid {
			http.Error(w, fmt.Sprintln(), http.StatusUnauthorized)
		}

		next(w, r)
	}
}