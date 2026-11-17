package server

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRoutes(t *testing.T) {
	built := fstest.MapFS{
		"index.html":         {Data: []byte("<!doctype html><title>teamKube</title>")},
		"assets/app-1a2b.js": {Data: []byte("console.log(1)")},
	}
	notBuilt := fstest.MapFS{".gitkeep": {}}

	tests := []struct {
		name       string
		ui         fstest.MapFS
		method     string
		path       string
		wantStatus int
		wantBody   string
		wantCache  string
	}{
		{name: "healthz", ui: built, method: http.MethodGet, path: "/healthz", wantStatus: http.StatusOK, wantBody: "ok"},
		{name: "healthz rejects POST", ui: built, method: http.MethodPost, path: "/healthz", wantStatus: http.StatusMethodNotAllowed},
		{name: "index", ui: built, method: http.MethodGet, path: "/", wantStatus: http.StatusOK, wantBody: "<title>teamKube</title>", wantCache: "no-cache"},
		{name: "hashed asset", ui: built, method: http.MethodGet, path: "/assets/app-1a2b.js", wantStatus: http.StatusOK, wantCache: "public, max-age=31536000, immutable"},
		{name: "missing file", ui: built, method: http.MethodGet, path: "/nope.txt", wantStatus: http.StatusNotFound},
		{name: "frontend not built", ui: notBuilt, method: http.MethodGet, path: "/", wantStatus: http.StatusServiceUnavailable, wantBody: "task dev"},
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := New(logger, tt.ui)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil))

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tt.wantBody)
			}
			if tt.wantCache != "" {
				if got := rec.Header().Get("Cache-Control"); got != tt.wantCache {
					t.Errorf("Cache-Control = %q, want %q", got, tt.wantCache)
				}
			}
		})
	}
}
