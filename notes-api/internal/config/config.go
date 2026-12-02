package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds every setting the app needs, read once at startup.
type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string

	// CORSAllowedOrigins are the exact browser origins (scheme://host:port)
	// allowed to call the API. "*" is refused because credentials are allowed.
	CORSAllowedOrigins []string
	// TrustedProxies are the proxy IPs/CIDRs whose X-Forwarded-For is
	// believed when finding the client IP. Empty means trust none.
	TrustedProxies []string
}

const minSecretLen = 32

// Load reads settings from the environment, loading .env first in
// development. Variables already set in the environment win over .env.
func Load() (Config, error) {
	_ = godotenv.Load() // a missing .env is fine: production sets real env vars

	cfg := Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),

		CORSAllowedOrigins: splitList(os.Getenv("CORS_ALLOWED_ORIGINS")),
		TrustedProxies:     splitList(os.Getenv("TRUSTED_PROXIES")),
	}

	if p, err := strconv.Atoi(cfg.Port); err != nil || p < 1 || p > 65535 {
		return Config{}, fmt.Errorf("PORT must be a number between 1 and 65535, got %q", cfg.Port)
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}
	if len(cfg.JWTSecret) < minSecretLen {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least %d characters", minSecretLen)
	}
	if len(cfg.CORSAllowedOrigins) == 0 {
		return Config{}, errors.New("CORS_ALLOWED_ORIGINS is required")
	}
	for _, o := range cfg.CORSAllowedOrigins {
		if o == "*" {
			return Config{}, errors.New(`CORS_ALLOWED_ORIGINS must list exact origins, not "*"`)
		}
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// splitList splits a comma-separated value, dropping blanks.
func splitList(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
