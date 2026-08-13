package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port        string
}

func LoadConfig() *Config {

	// Try loading .env from current directory, parent directory, or two levels up (root)
	if err := godotenv.Load(); err != nil {
		if err := godotenv.Load("../../.env"); err != nil {
			if err := godotenv.Load("../.env"); err != nil {
				log.Println("Warning: .env file not found, using environment variables")
			} else {
				log.Println("Loaded .env from ../.env")
			}
		} else {
			log.Println("Loaded .env from ../../.env")
		}
	} else {
		log.Println("Loaded .env from local path")
	}

	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", ""),
		Port:        getEnv("AUTH_SERVICE_PORT", "8081"),
	}
}

func getEnv(key string, defaultValue string) string {

	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	return value
}