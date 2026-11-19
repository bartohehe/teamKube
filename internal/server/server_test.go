package server

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bartohehe/teamkube/internal/live"
)

var discard = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestRoutes(t *testing.T) {
	built := fstest.MapFS{
		"index.html":         {Data: []byte("<!doctype html><title>teamKube</title>")},
		"assets/app-1a2b.js": {Data: []byte("console.log(1)")},
	}
	notBuilt := fstest.MapFS{".gitkeep": {}}

	synced := live.NewHub()
	synced.Publish([]byte(`{"apps":[]}`))
	syncing := live.NewHub()

	tests := []struct {
		name       string
		ui         fstest.MapFS
		hub        *live.Hub
		method     string
		path       string
		wantStatus int
		wantBody   string
		wantCache  string
	}{
		{name: "healthz", method: http.MethodGet, path: "/healthz", wantStatus: http.StatusOK, wantBody: "ok"},
		{name: "healthz rejects POST", method: http.MethodPost, path: "/healthz", wantStatus: http.StatusMethodNotAllowed},
		{name: "healthz while syncing", hub: syncing, method: http.MethodGet, path: "/healthz", wantStatus: http.StatusOK},
		{name: "readyz", method: http.MethodGet, path: "/readyz", wantStatus: http.StatusOK},
		{name: "readyz while syncing", hub: syncing, method: http.MethodGet, path: "/readyz", wantStatus: http.StatusServiceUnavailable},
		{name: "snapshot", method: http.MethodGet, path: "/api/snapshot", wantStatus: http.StatusOK, wantBody: `{"apps":[]}`, wantCache: "no-store"},
		{name: "snapshot while syncing", hub: syncing, method: http.MethodGet, path: "/api/snapshot", wantStatus: http.StatusServiceUnavailable, wantBody: `"error":"syncing"`},
		{name: "unknown api path", method: http.MethodGet, path: "/api/nope", wantStatus: http.StatusNotFound, wantBody: `"error":"not_found"`},
		{name: "index", method: http.MethodGet, path: "/", wantStatus: http.StatusOK, wantBody: "<title>teamKube</title>", wantCache: "no-cache"},
		{name: "hashed asset", method: http.MethodGet, path: "/assets/app-1a2b.js", wantStatus: http.StatusOK, wantCache: "public, max-age=31536000, immutable"},
		{name: "missing file", method: http.MethodGet, path: "/nope.txt", wantStatus: http.StatusNotFound},
		{name: "frontend not built", ui: notBuilt, method: http.MethodGet, path: "/", wantStatus: http.StatusServiceUnavailable, wantBody: "task dev"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ui, hub := tt.ui, tt.hub
			if ui == nil {
				ui = built
			}
			if hub == nil {
				hub = synced
			}
			h := New(Options{Auth: allowAll{}, Logger: discard, UI: ui, Snapshots: hub})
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

func TestStream(t *testing.T) {
	hub := live.NewHub()
	hub.Publish([]byte(`{"v":1}`))

	srv := httptest.NewServer(New(Options{Auth: allowAll{}, Logger: discard, UI: fstest.MapFS{}, Snapshots: hub, Heartbeat: 20 * time.Millisecond}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("Content-Type = %q", ct)
	}

	lines := bufio.NewScanner(resp.Body)
	next := func() string {
		t.Helper()
		if !lines.Scan() {
			t.Fatalf("stream ended: %v", lines.Err())
		}
		return lines.Text()
	}

	// The current snapshot comes first.
	if got := next(); got != "event: snapshot" {
		t.Fatalf("line = %q", got)
	}
	if got := next(); got != `data: {"v":1}` {
		t.Fatalf("line = %q", got)
	}
	_ = next() // blank line ends the event

	// A new snapshot follows; heartbeats may come in between.
	hub.Publish([]byte(`{"v":2}`))
	for {
		line := next()
		if line == `data: {"v":2}` {
			break
		}
		if line != "" && line != ": ping" && line != "event: snapshot" {
			t.Fatalf("unexpected line %q", line)
		}
	}
}

// allowAll treats every request as logged in, for tests of other handlers.
type allowAll struct{}

func (allowAll) Login(string, string) (string, error) { return "token", nil }
func (allowAll) Valid(string) bool                    { return true }
func (allowAll) Logout(string)                        {}
