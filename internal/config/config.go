package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App       AppConfig
	HTTP      HTTPConfig
	Migration MigrationConfig
	Postgres  PostgresConfig
	Redis     RedisConfig
	Logger    LoggerConfig
}

type AppConfig struct {
	Name string
	Env  string
}

type HTTPConfig struct {
	Port              string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ResponseTimeout   time.Duration
	MaxBodyBytes      int64
	ShutdownTimeout   time.Duration
}

type MigrationConfig struct {
	Dir string
}

type PostgresConfig struct {
	DSN         string
	MaxPoolSize int32
}

type RedisConfig struct {
	Address  string
	Password string
	DB       int
	TTL      int
}

type LoggerConfig struct {
	Level  string
	Format string
}

func Load() (*Config, error) {
	_ = godotenv.Load(".env")

	c := Config{
		App: AppConfig{
			Name: getEnv("APP_NAME", "comment-tree"),
			Env:  getEnv("APP_ENV", "local"),
		},
		HTTP: HTTPConfig{
			Port:              getEnv("APP_HTTP_PORT", "8080"),
			ReadHeaderTimeout: durationEnv("APP_HTTP_READ_HEADER_TIMEOUT", 5*time.Second),
			ReadTimeout:       durationEnv("APP_HTTP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:      durationEnv("APP_HTTP_WRITE_TIMEOUT", 10*time.Second),
			IdleTimeout:       durationEnv("APP_HTTP_IDLE_TIMEOUT", 60*time.Second),
			ResponseTimeout:   durationEnv("APP_HTTP_RESPONSE_TIMEOUT", 5*time.Second),
			MaxBodyBytes:      int64Env("APP_HTTP_MAX_BODY_BYTES", 1<<20),
			ShutdownTimeout:   durationEnv("APP_HTTP_SHUTDOWN_TIMEOUT", 10*time.Second),
		},
		Migration: MigrationConfig{
			Dir: getEnv("APP_MIGRATION_DIR", "migrations"),
		},
		Postgres: PostgresConfig{
			DSN:         getEnv("APP_POSTGRES_DSN", ""),
			MaxPoolSize: int32Env("APP_POSTGRES_MAX_POOL_SIZE", 10),
		},
		Redis: RedisConfig{
			Address:  getEnv("APP_REDIS_ADDRESS", ""),
			Password: getEnv("APP_REDIS_PASSWORD", ""),
			DB:       intEnv("APP_REDIS_DB", 0),
			TTL:      intEnv("APP_REDIS_TTL_SECONDS", 300),
		},
		Logger: LoggerConfig{
			Level:  getEnv("APP_LOGGER_LEVEL", "info"),
			Format: getEnv("APP_LOGGER_FORMAT", "console"),
		},
	}

	if c.Postgres.DSN == "" {
		return nil, fmt.Errorf("APP_POSTGRES_DSN is required")
	}

	return &c, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func intEnv(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func int32Env(key string, fallback int32) int32 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return fallback
	}
	return int32(parsed)
}

func int64Env(key string, fallback int64) int64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
