package middleware

import (
	"context"
	"net/http"
	"safira/internal/auth"
	"safira/internal/util"
	"strings"
)

type contextKey string

const userIDkey contextKey = "userID"

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			util.Log(util.Error, "token not provided")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		const prefix = "Bearer "
		if !strings.HasPrefix(header, prefix) {
			util.Log(util.Error, "invalid authorization header format")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		tokenString := strings.TrimPrefix(header, prefix)

		claims, err := auth.ParseToken(tokenString)
		if err != nil {
			util.Log(util.Error, "invalid or expired token")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDkey, claims.ID)
		next(w, r.WithContext(ctx))
	}
}

func UserIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(userIDkey).(int)
	return id, ok
}
