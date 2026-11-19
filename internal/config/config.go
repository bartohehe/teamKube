// Package config reads the runtime configuration from environment variables.
package config

import (
	"fmt"
	"log/slog"
	"time"
)

// Config holds everything the process needs to start.
type Config struct {
	// Addr is the TCP address the HTTP server listens on.
	Addr string
	// LogLevel controls the verbosity of the structured logger.
	LogLevel slog.Level
	// TroubleAfter is how long a pod may stay starting before it counts
	// as trouble ("Kłopoty").
	TroubleAfter time.Duration
	// PasswordHash is the argon2id hash of the panel password. Required:
	// the panel never runs without login.
	PasswordHash string
}

// Environment variable names.
const (
	EnvAddr         = "TEAMKUBE_ADDR"
	EnvLogLevel     = "TEAMKUBE_LOG_LEVEL"
	EnvTroubleAfter = "TEAMKUBE_TROUBLE_AFTER"
	EnvPasswordHash = "TEAMKUBE_PASSWORD_HASH"
)

// Defaults used when a variable is empty or unset.
const (
	DefaultAddr         = ":8080"
	DefaultTroubleAfter = 3 * time.Minute
)

// FromEnv builds a Config using getenv to look up variables.
//
// Taking getenv as a parameter (instead of calling os.Getenv directly) keeps
// the function pure, so tests can pass a map lookup without touching the real
// process environment.
func FromEnv(getenv func(string) string) (Config, error) {
	cfg := Config{
		Addr:         DefaultAddr,
		LogLevel:     slog.LevelInfo,
		TroubleAfter: DefaultTroubleAfter,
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

	if v := getenv(EnvTroubleAfter); v != "" {
		// Go duration syntax: "90s", "3m", "1h30m".
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvTroubleAfter, err)
		}
		if d <= 0 {
			return Config{}, fmt.Errorf("%s: must be positive, got %s", EnvTroubleAfter, v)
		}
		cfg.TroubleAfter = d
	}

	cfg.PasswordHash = getenv(EnvPasswordHash)
	if cfg.PasswordHash == "" {
		return Config{}, fmt.Errorf("%s is required; create one with: teamkube hash-password", EnvPasswordHash)
	}

	return cfg, nil
}
