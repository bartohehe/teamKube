// Package config reads the runtime configuration from environment variables.
package config

import (
	"fmt"
	"log/slog"
)

// Config holds everything the process needs to start.
type Config struct {
	// Addr is the TCP address the HTTP server listens on.
	Addr string
	// LogLevel controls the verbosity of the structured logger.
	LogLevel slog.Level
}

// Environment variable names.
const (
	EnvAddr     = "TEAMKUBE_ADDR"
	EnvLogLevel = "TEAMKUBE_LOG_LEVEL"
)

// DefaultAddr is used when TEAMKUBE_ADDR is empty or unset.
const DefaultAddr = ":8080"

// FromEnv builds a Config using getenv to look up variables.
//
// Taking getenv as a parameter (instead of calling os.Getenv directly) keeps
// the function pure, so tests can pass a map lookup without touching the real
// process environment.
func FromEnv(getenv func(string) string) (Config, error) {
	cfg := Config{
		Addr:     DefaultAddr,
		LogLevel: slog.LevelInfo,
	}

	if v := getenv(EnvAddr); v != "" {
		cfg.Addr = v
	}

	if v := getenv(EnvLogLevel); v != "" {
		// slog.Level implements encoding.TextUnmarshaler and accepts
		// "debug", "info", "warn" and "error" (case-insensitive).
		if err := cfg.LogLevel.UnmarshalText([]byte(v)); err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvLogLevel, err)
		}
	}

	return cfg, nil
}
