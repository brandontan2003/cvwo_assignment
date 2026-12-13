// Package config loads settings from environment variables once at startup.
// Nothing else in the backend reads os.Getenv.
package config

import (
	"errors"
	"os"
	"strconv"
	"time"
)

const minJWTSecretLength = 32

type Config struct {
	Port         string
	DatabaseURL  string
	JWTSecret    []byte
	TokenTTL     time.Duration
	CookieSecure bool // true when served over HTTPS (production)
	DocsEnabled  bool // serve /docs and /openapi.yaml; keep false in production
}

func Load() (Config, error) {
	cfg := Config{
		Port:         getEnv("PORT", "8000"),
		DatabaseURL:  os.Getenv("DB_URL"),
		JWTSecret:    []byte(os.Getenv("JWT_SECRET")),
		TokenTTL:     24 * time.Hour,
		CookieSecure: getBool("COOKIE_SECURE", false),
		DocsEnabled:  getBool("DOCS_ENABLED", false),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DB_URL is required")
	}
	if len(cfg.JWTSecret) < minJWTSecretLength {
		return Config{}, errors.New("JWT_SECRET must be at least 32 characters")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getBool(key string, fallback bool) bool {
	v, err := strconv.ParseBool(os.Getenv(key))
	if err != nil {
		return fallback
	}
	return v
}
