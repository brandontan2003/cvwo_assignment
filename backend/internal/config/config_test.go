package config

import (
	"testing"
	"time"
)

func TestLoadSessionLifetimeIsOneHour(t *testing.T) {
	t.Setenv("DB_URL", "postgres://user:pass@localhost:5432/test")
	t.Setenv("JWT_SECRET", "test-secret-test-secret-test-secret")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.TokenTTL != time.Hour {
		t.Errorf("TokenTTL = %v, want %v", cfg.TokenTTL, time.Hour)
	}
}
