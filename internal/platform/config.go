package platform

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	ServerAddr      string
	DatabaseURL     string
	RedisAddr       string
	ShutdownTimeout time.Duration
}

func LoadConfig() (Config, error) {
	shutdownTimeout := 10 * time.Second
	if rawTimeout, ok := os.LookupEnv("SHUTDOWN_TIMEOUT"); ok && rawTimeout != "" {
		parsed, err := time.ParseDuration(rawTimeout)
		if err != nil {
			return Config{}, fmt.Errorf("invalid SHUTDOWN_TIMEOUT: %w", err)
		}
		shutdownTimeout = parsed
	}

	cfg := Config{
		ServerAddr:      getEnvOrDefault("SERVER_ADDR", ":8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		RedisAddr:       getEnvOrDefault("REDIS_ADDR", "localhost:6379"),
		ShutdownTimeout: shutdownTimeout,
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("missing required env var DATABASE_URL")
	}
	if cfg.RedisAddr == "" {
		return Config{}, fmt.Errorf("missing required env var REDIS_ADDR")
	}

	return cfg, nil
}

func getEnvOrDefault(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}
