package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds every runtime setting the server needs. Nothing here is
// hardcoded elsewhere in the codebase, so deployment environments only ever
// need to set environment variables.
type Config struct {
	Env         string
	Port        string
	DatabaseURL string

	JWTSecret      string
	JWTExpiry      time.Duration
	CookieSecure   bool
	CookieDomain   string
	AllowedOrigins []string
}

func Load() *Config {
	// Loading a .env file is a convenience for local development only;
	// in production, environment variables should be set by the platform.
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, relying on process environment")
	}

	expiryHours := getEnvInt("JWT_EXPIRY_HOURS", 168)

	cfg := &Config{
		Env:            getEnv("ENV", "development"),
		Port:           getEnv("PORT", "8070"),
		DatabaseURL:    mustGetEnv("DATABASE_URL"),
		JWTSecret:      mustGetEnv("JWT_SECRET"),
		JWTExpiry:      time.Duration(expiryHours) * time.Hour,
		CookieSecure:   getEnv("COOKIE_SECURE", "false") == "true",
		CookieDomain:   getEnv("COOKIE_DOMAIN", "localhost"),
		AllowedOrigins: splitAndTrim(getEnv("ALLOWED_ORIGINS", "http://localhost:3000")),
	}

	if cfg.Env == "production" && cfg.JWTSecret == "change-this-to-a-long-random-string" {
		log.Fatal("refusing to start in production with the default JWT_SECRET")
	}

	return cfg
}

func (c *Config) IsProduction() bool {
	return c.Env == "production"
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func mustGetEnv(key string) string {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		log.Fatalf("required environment variable %s is not set", key)
	}
	return v
}

func getEnvInt(key string, fallback int) int {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func splitAndTrim(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
