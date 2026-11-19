package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

type api struct {
	log       *slog.Logger
	snapshots Snapshots
	logs      LogSource
	actions   Actions
	auth      Authenticator
	heartbeat time.Duration
}

// errorBody is the JSON shape of every API error. Code is a stable,
// machine-readable word; the frontend turns it into a Polish message.
type errorBody struct {
	Error string `json:"error"`
}

// Error codes.
const (
	codeSyncing = "syncing" // informer caches are not ready yet
)

func writeError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorBody{Error: code})
}

// handleReadyz turns ready once the first snapshot exists, which happens
// only after the informer caches have synced.
func (a *api) handleReadyz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if a.snapshots.Current() == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("syncing\n"))
		return
	}
	_, _ = w.Write([]byte("ok\n"))
}

// handleSnapshot returns the current party state as JSON.
func (a *api) handleSnapshot(w http.ResponseWriter, _ *http.Request) {
	snap := a.snapshots.Current()
	if snap == nil {
		writeError(w, http.StatusServiceUnavailable, codeSyncing)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(snap)
}

// handleStream sends every new snapshot as a Server-Sent Event:
//
//	event: snapshot
//	data: {...}
//
// SSE is plain HTTP: one long response the server keeps writing to. The
// browser's EventSource reconnects on its own after a network error.
func (a *api) handleStream(w http.ResponseWriter, r *http.Request) {
	sse, ok := startSSE(w, a)
	if !ok {
		return
	}

	updates, cancel := a.snapshots.Subscribe()
	defer cancel()

	heartbeat := time.NewTicker(a.heartbeat)
	defer heartbeat.Stop()

	for {
		var err error
		select {
		case <-r.Context().Done():
			return
		case snap := <-updates:
			// The snapshot is already JSON, so it goes out as is.
			err = sse.raw("event: snapshot\ndata: ", snap, true)
		case <-heartbeat.C:
			err = sse.comment("ping")
		}
		if err != nil {
			return // the client went away
		}
	}
}
