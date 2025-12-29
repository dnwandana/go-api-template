package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                  string
	DatabaseURL           string
	AccessTokenSecret     string
	RefreshTokenSecret    string
	AccessTokenExpiresIn  string
	RefreshTokenExpiresIn string
	AllowedOrigins        []string
}

// Load loads the configuration from environment variables or .env file
func Load() *Config {
	// attempt to load .env from current or parent directory
	// we ignore errors here because .env might not exist in production (using real env vars)
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")

	return &Config{
		Port:                  getEnv("PORT", "3000"),
		DatabaseURL:           getEnv("DATABASE_URL", ""),
		AccessTokenSecret:     getEnv("ACCESS_TOKEN_SECRET", "access-secret"),
		RefreshTokenSecret:    getEnv("REFRESH_TOKEN_SECRET", "refresh-secret"),
		AccessTokenExpiresIn:  getEnv("ACCESS_TOKEN_EXPIRES_IN", "15m"),
		RefreshTokenExpiresIn: getEnv("REFRESH_TOKEN_EXPIRES_IN", "168h"), // 7d = 168h
		AllowedOrigins:        strings.Split(getEnv("ALLOWED_ORIGINS", "*"), ","),
	}
}

// getEnv retrieves the value of the environment variable named by the key
// if the variable is present in the environment the value (which may be empty) is returned
// otherwise the fallback value is returned
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
