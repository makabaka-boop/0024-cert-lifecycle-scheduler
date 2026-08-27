package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds runtime configuration sourced from environment variables.
type Config struct {
	HTTPAddr        string
	DatabaseURL     string
	DefaultLeadDays int
	ScanInterval    time.Duration
}

// Load reads configuration from the environment with sensible defaults.
func Load() Config {
	return Config{
		HTTPAddr:        envStr("HTTP_ADDR", ":8080"),
		DatabaseURL:     envStr("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/certlifecycle?sslmode=disable"),
		DefaultLeadDays: envInt("DEFAULT_LEAD_DAYS", 30),
		ScanInterval:    envDuration("SCAN_INTERVAL", time.Minute),
	}
}

func envStr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
