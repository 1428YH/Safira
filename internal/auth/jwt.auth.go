package auth

import (
	"safira/internal/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte(config.C.JWT_KEY)

func GenerateToken(id int) (string, error) {
	claims := jwt.MapClaims {
		"user_id": id, 
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}