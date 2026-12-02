package config

import (
	"strings"
	"testing"
)

func setValid(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("JWT_SECRET", "test-secret-that-is-at-least-32-chars")
	t.Setenv("CORS_ALLOWED_ORIGINS", " http://localhost:3000 , ,http://localhost:5173")
	t.Setenv("TRUSTED_PROXIES", "")
	t.Setenv("APP_ENV", "")
	t.Setenv("LOG_LEVEL", "")
}

func TestLoadDefaultsAndLists(t *testing.T) {
	setValid(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want default 8080", cfg.Port)
	}
	if got := strings.Join(cfg.CORSAllowedOrigins, "|"); got != "http://localhost:3000|http://localhost:5173" {
		t.Errorf("CORSAllowedOrigins = %q", got)
	}
	if cfg.AppEnv != "development" || cfg.LogLevel != "info" {
		t.Errorf("AppEnv, LogLevel = %q, %q; want development, info", cfg.AppEnv, cfg.LogLevel)
	}
	if len(cfg.TrustedProxies) != 0 {
		t.Errorf("TrustedProxies = %v, want none", cfg.TrustedProxies)
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		key, value, wantErr string
	}{
		{"DATABASE_URL", "", "DATABASE_URL is required"},
		{"JWT_SECRET", "", "JWT_SECRET is required"},
		{"JWT_SECRET", "short", "JWT_SECRET must be at least 32 characters"},
		{"PORT", "abc", "PORT must be a number"},
		{"PORT", "70000", "PORT must be a number"},
		{"CORS_ALLOWED_ORIGINS", "", "CORS_ALLOWED_ORIGINS is required"},
		{"CORS_ALLOWED_ORIGINS", "http://a.com,*", `not "*"`},
		{"APP_ENV", "staging", "APP_ENV must be development or production"},
		{"LOG_LEVEL", "loud", "LOG_LEVEL must be one of"},
	}
	for _, tt := range tests {
		t.Run(tt.key+"="+tt.value, func(t *testing.T) {
			setValid(t)
			t.Setenv(tt.key, tt.value)
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Load() error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}
