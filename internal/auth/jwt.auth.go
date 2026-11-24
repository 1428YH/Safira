package auth

import (
	"fmt"
	"safira/internal/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	ID int `json:"id"`
	jwt.RegisteredClaims
}

func GenerateToken(id int) (string, error) {
	if config.C.JWT_KEY == "" {
		return "", fmt.Errorf("JWT_KEY is not configured")
	}

	claims := Claims{
		ID: id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.C.JWT_KEY))
}

func ParseToken(tokenString string) (*Claims, error) {
	if config.C.JWT_KEY == "" {
		return nil, fmt.Errorf("JWT_KEY is not configured")
	}

	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(config.C.JWT_KEY), nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}
