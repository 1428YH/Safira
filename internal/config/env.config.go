package config

import (
	"os"
	"safira/internal/util"

	"github.com/joho/godotenv"
)

type Config struct {
	DATABASE_URL string
	JWT_KEY string
	ENCRYPT_KEY string
}

var C Config 

func mustGetenv(key string) string {
	env := os.Getenv(key)
	if env == "" {
		util.Log(util.Fatal, ".env is empty")
	}

	return env
}

func loadConfig() Config {
	err := godotenv.Load()
	if err != nil {
		util.Log(util.Fatal, "error loading .env: %v", err)
	}

	return Config{
		DATABASE_URL: mustGetenv("DATABASE_URL"),
		JWT_KEY: mustGetenv("JWT_KEY"),
		ENCRYPT_KEY: mustGetenv("ENCRYPT_KEY"),
	}
}

func Load() {
	C = loadConfig()
}