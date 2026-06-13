package config

import (
	"os"
)

// Config holds application configuration
type Config struct {
	DatabaseURL string
	Port        string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://user:password@localhost:5432/age_calculator?sslmode=disable"),
		Port:        getEnv("PORT", "3000"),
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
