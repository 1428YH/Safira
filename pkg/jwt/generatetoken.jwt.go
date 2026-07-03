package jwt

import (
	"safira/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secret []byte = []byte(config.LoadEnv("JWT_SECRET")) 

func GenerateToken(userID int) (string, error) {
	claims := jwt.MapClaims{
		"user-id": userID,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}