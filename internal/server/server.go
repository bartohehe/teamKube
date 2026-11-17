// Package server wires HTTP routes to handlers.
package server

import (
	"io/fs"
	"log/slog"
	"net/http"
)

// New returns the root HTTP handler.
//
// Routing uses the method and wildcard patterns added to net/http in Go 1.22,
// for example "GET /healthz". A request with a matching path but another
// method gets 405 Method Not Allowed automatically.
func New(logger *slog.Logger, ui fs.FS) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.Handle("GET /", staticHandler(logger, ui))

	return mux
}

// handleHealthz reports that the process is alive. It never checks the
// cluster: a liveness probe that depends on the API server would make
// Kubernetes restart the panel whenever the API server has a hiccup.
func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok\n"))
}
