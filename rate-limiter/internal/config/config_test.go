package config_test

import (
	"testing"
	"time"

	"github.com/matiasromera/rate-limiter/internal/config"
)

func TestFromEnvUsesDefaults(t *testing.T) {
	clearConfigEnv(t)

	cfg, err := config.FromEnv()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.Address != ":8080" {
		t.Fatalf("address = %q, want :8080", cfg.Address)
	}
	if cfg.Capacity != 5 {
		t.Fatalf("capacity = %d, want 5", cfg.Capacity)
	}
	if cfg.Window != time.Minute {
		t.Fatalf("window = %s, want 1m", cfg.Window)
	}
}

func TestFromEnvRejectsInvalidCapacity(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("RATE_LIMIT_CAPACITY", "0")

	_, err := config.FromEnv()
	if err == nil {
		t.Fatal("expected error for zero capacity")
	}
}

func TestFromEnvRejectsInvalidWindow(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("RATE_LIMIT_WINDOW", "-1s")

	_, err := config.FromEnv()
	if err == nil {
		t.Fatal("expected error for negative window")
	}
}

func clearConfigEnv(t *testing.T) {
	t.Helper()

	t.Setenv("HTTP_ADDR", "")
	t.Setenv("RATE_LIMIT_CAPACITY", "")
	t.Setenv("RATE_LIMIT_WINDOW", "")
}
