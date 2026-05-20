package config

import (
	"fmt"

	wbfconfig "github.com/wb-go/wbf/config"
)

type Config struct {
	App      AppConfig      `mapstructure:"app"`
	HTTP     HTTPConfig     `mapstructure:"http"`
	Postgres PostgresConfig `mapstructure:"postgres"`
	Logger   LoggerConfig   `mapstructure:"logger"`
}

type AppConfig struct {
	Name string `mapstructure:"name"`
	Env  string `mapstructure:"env"`
}

type HTTPConfig struct {
	Port string `mapstructure:"port"`
}

type PostgresConfig struct {
	DSN         string `mapstructure:"dsn"`
	MaxPoolSize int32  `mapstructure:"max_pool_size"`
}

type LoggerConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

func Load(path string) (*Config, error) {
	cfg := wbfconfig.New()

	if err := cfg.LoadConfigFiles(path); err != nil {
		return nil, fmt.Errorf("load config file: %w", err)
	}
	cfg.EnableEnv("APP")

	var c Config
	if err := cfg.Unmarshal(&c); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	if c.App.Name == "" {
		c.App.Name = "comment-tree"
	}
	if c.App.Env == "" {
		c.App.Env = "local"
	}
	if c.HTTP.Port == "" {
		c.HTTP.Port = "8080"
	}
	if c.Postgres.MaxPoolSize == 0 {
		c.Postgres.MaxPoolSize = 10
	}
	if c.Logger.Level == "" {
		c.Logger.Level = "info"
	}
	if c.Logger.Format == "" {
		c.Logger.Format = "console"
	}

	return &c, nil
}
