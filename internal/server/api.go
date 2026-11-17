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
	// ResponseController (Go 1.20) reaches Flush through middleware
	// wrappers, where a type assertion to http.Flusher would fail.
	rc := http.NewResponseController(w)

	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("Connection", "keep-alive")
	// Tells nginx-style reverse proxies not to buffer the stream.
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	if err := rc.Flush(); err != nil {
		a.log.Warn("stream cannot flush", "err", err)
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
			// json.Marshal output has no newlines, so one data line is enough.
			_, err = w.Write([]byte("event: snapshot\ndata: "))
			if err == nil {
				_, err = w.Write(snap)
			}
			if err == nil {
				_, err = w.Write([]byte("\n\n"))
			}
		case <-heartbeat.C:
			// Lines starting with ':' are comments; EventSource ignores them.
			_, err = w.Write([]byte(": ping\n\n"))
		}
		if err == nil {
			err = rc.Flush()
		}
		if err != nil {
			return // the client went away
		}
	}
}
