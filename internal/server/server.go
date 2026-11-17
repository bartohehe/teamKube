// Package server wires HTTP routes to handlers.
package server

import (
	"io/fs"
	"log/slog"
	"net/http"
	"time"
)

// Snapshots is the part of live.Hub the handlers use. Depending on a small
// interface instead of the concrete type keeps the handlers easy to test.
type Snapshots interface {
	Current() []byte
	Subscribe() (<-chan []byte, func())
}

// Options configures the handler.
type Options struct {
	Logger *slog.Logger
	// UI is the built frontend (web.Dist()).
	UI fs.FS
	// Snapshots provides the party state.
	Snapshots Snapshots
	// Logs opens pod logs.
	Logs LogSource
	// Actions runs Wskrześ, Odnów siły and Odpraw.
	Actions Actions
	// Heartbeat is how often an idle stream sends a comment line, so that
	// proxies do not close it. Zero means 25 seconds.
	Heartbeat time.Duration
}

// New returns the root HTTP handler.
//
// Routing uses the method and wildcard patterns added to net/http in Go 1.22,
// for example "GET /healthz". A request with a matching path but another
// method gets 405 Method Not Allowed automatically.
func New(opts Options) http.Handler {
	if opts.Heartbeat == 0 {
		opts.Heartbeat = 25 * time.Second
	}
	a := &api{log: opts.Logger, snapshots: opts.Snapshots, logs: opts.Logs, actions: opts.Actions, heartbeat: opts.Heartbeat}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("GET /readyz", a.handleReadyz)
	mux.HandleFunc("GET /api/snapshot", a.handleSnapshot)
	mux.HandleFunc("GET /api/stream", a.handleStream)
	mux.HandleFunc("GET /api/pods/{namespace}/{name}/logs", a.handlePodLogs)

	// Every state-changing endpoint is a POST behind guardWrite.
	mux.HandleFunc("POST /api/pods/{namespace}/{name}/revive", guardWrite(a.handleRevive))
	mux.HandleFunc("POST /api/apps/{namespace}/{key}/restart", guardWrite(a.handleRestart))
	mux.HandleFunc("POST /api/apps/{namespace}/{key}/dismiss", guardWrite(a.handleDismiss))

	mux.HandleFunc("GET /api/", handleAPINotFound)
	mux.Handle("GET /", staticHandler(opts.Logger, opts.UI))

	return mux
}

// handleHealthz reports that the process is alive. It never checks the
// cluster: a liveness probe that depends on the API server would make
// Kubernetes restart the panel whenever the API server has a hiccup.
func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok\n"))
}

// handleAPINotFound keeps unknown /api/ paths from falling through to the
// frontend file server.
func handleAPINotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not_found")
}
