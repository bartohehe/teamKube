package config

import (
	"log/slog"
	"maps"
	"testing"
	"time"
)

const hash = "$argon2id$v=19$m=65536,t=3,p=2$c2FsdA$a2V5"

func TestFromEnv(t *testing.T) {
	// with returns the minimal valid environment plus extra variables.
	with := func(extra map[string]string) map[string]string {
		env := map[string]string{EnvPasswordHash: hash}
		maps.Copy(env, extra)
		return env
	}

	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{
			name: "defaults",
			env:  with(nil),
			want: Config{Addr: DefaultAddr, LogLevel: slog.LevelInfo, TroubleAfter: DefaultTroubleAfter, PasswordHash: hash},
		},
		{
			name: "custom values",
			env:  with(map[string]string{EnvAddr: "127.0.0.1:9000", EnvLogLevel: "DEBUG", EnvTroubleAfter: "90s"}),
			want: Config{Addr: "127.0.0.1:9000", LogLevel: slog.LevelDebug, TroubleAfter: 90 * time.Second, PasswordHash: hash},
		},
		{name: "password hash is required", env: map[string]string{}, wantErr: true},
		{name: "invalid level", env: with(map[string]string{EnvLogLevel: "loud"}), wantErr: true},
		{name: "invalid duration", env: with(map[string]string{EnvTroubleAfter: "3 minutes"}), wantErr: true},
		{name: "zero duration", env: with(map[string]string{EnvTroubleAfter: "0s"}), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FromEnv(func(k string) string { return tt.env[k] })
			if (err != nil) != tt.wantErr {
				t.Fatalf("FromEnv() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("FromEnv() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
