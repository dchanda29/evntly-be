package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port            string
	AppEnv          string
	MongoURI        string
	MongoDatabase   string
	JWTSecret       string
	FrontendURL     string
	AIProvider      string
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		Port:          getEnv("PORT", "8080"),
		AppEnv:        getEnv("APP_ENV", "development"),
		MongoURI:      getEnv("MONGODB_URI", "mongodb://localhost:27017"),
		MongoDatabase: getEnv("MONGODB_DATABASE", "evntly"),
		JWTSecret:     getEnv("JWT_SECRET", "change-me-in-production"),
		FrontendURL:   getEnv("FRONTEND_URL", "http://localhost:3000"),
		AIProvider:    getEnv("AI_PROVIDER", "template"),
	}
}

func getEnv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
