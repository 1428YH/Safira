package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv(env string) string {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("error loading .env file")
	}

	secret := os.Getenv(env) 
	
	return secret
} 