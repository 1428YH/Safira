package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error load .env")
	}
}

func LoadEnv(key string) string {
	return os.Getenv(key)
}