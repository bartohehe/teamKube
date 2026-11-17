package config

import (
	"log/slog"
	"testing"
	"time"
)

func TestFromEnv(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr bool
	}{
		{
			name: "defaults",
			env:  map[string]string{},
			want: Config{Addr: DefaultAddr, LogLevel: slog.LevelInfo, TroubleAfter: DefaultTroubleAfter},
		},
		{
			name: "custom values",
			env:  map[string]string{EnvAddr: "127.0.0.1:9000", EnvLogLevel: "DEBUG", EnvTroubleAfter: "90s"},
			want: Config{Addr: "127.0.0.1:9000", LogLevel: slog.LevelDebug, TroubleAfter: 90 * time.Second},
		},
		{name: "invalid level", env: map[string]string{EnvLogLevel: "loud"}, wantErr: true},
		{name: "invalid duration", env: map[string]string{EnvTroubleAfter: "3 minutes"}, wantErr: true},
		{name: "zero duration", env: map[string]string{EnvTroubleAfter: "0s"}, wantErr: true},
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
