package config

import (
	"testing"
	"time"
)

func TestLoadReadsEnvOnly(t *testing.T) {
	t.Setenv("APP_POSTGRES_DSN", "postgres://user:pass@localhost:5432/comments?sslmode=disable")
	t.Setenv("APP_HTTP_PORT", "9090")
	t.Setenv("APP_HTTP_RESPONSE_TIMEOUT", "250ms")
	t.Setenv("APP_HTTP_MAX_BODY_BYTES", "12345")
	t.Setenv("APP_REDIS_ADDRESS", "localhost:6379")
	t.Setenv("APP_REDIS_TTL_SECONDS", "42")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.HTTP.Port != "9090" {
		t.Fatalf("HTTP port = %q, want 9090", cfg.HTTP.Port)
	}
	if cfg.HTTP.ResponseTimeout != 250*time.Millisecond {
		t.Fatalf("response timeout = %s, want 250ms", cfg.HTTP.ResponseTimeout)
	}
	if cfg.HTTP.MaxBodyBytes != 12345 {
		t.Fatalf("max body bytes = %d, want 12345", cfg.HTTP.MaxBodyBytes)
	}
	if cfg.Redis.Address != "localhost:6379" {
		t.Fatalf("redis address = %q, want localhost:6379", cfg.Redis.Address)
	}
	if cfg.Redis.TTL != 42 {
		t.Fatalf("redis ttl = %d, want 42", cfg.Redis.TTL)
	}
}

func TestLoadRequiresPostgresDSN(t *testing.T) {
	t.Setenv("APP_POSTGRES_DSN", "")

	_, err := Load()
	if err == nil {
		t.Fatal("Load error is nil, want required postgres dsn error")
	}
}
