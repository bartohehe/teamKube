package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/bartohehe/teamkube/internal/cluster"
)

// LogSource opens pod logs; *cluster.Cluster implements it.
type LogSource interface {
	PodLogs(ctx context.Context, namespace, name, container string, previous bool) (io.ReadCloser, error)
}

// ErrNotReady is returned by a LogSource that is not connected yet.
var ErrNotReady = errors.New("cluster not ready")

// Log stream error codes, phrased by the frontend.
const (
	codeNotFound    = "not_found"   // pod or container is gone
	codeForbidden   = "forbidden"   // RBAC does not allow pods/log
	codeWaiting     = "waiting"     // container has not started yet
	codeNoPrevious  = "no_previous" // no earlier run to read
	codeUnavailable = "unavailable" // anything else; worth a retry
)

// maxLogLine caps one log line. Longer lines end the stream with an
// error instead of eating memory.
const maxLogLine = 1 << 20

// logLine is one event of a log stream.
type logLine struct {
	// Time is the RFC 3339 timestamp the kubelet added, or "".
	Time string `json:"time"`
	Text string `json:"text"`
}

// parseLogLine splits the timestamp that Timestamps: true puts in front of
// every line. Lines without a valid timestamp are kept whole.
func parseLogLine(s string) logLine {
	s = strings.TrimRight(s, "\r")
	ts, text, found := strings.Cut(s, " ")
	if found {
		if _, err := time.Parse(time.RFC3339Nano, ts); err == nil {
			return logLine{Time: ts, Text: text}
		}
	}
	return logLine{Text: s}
}

// logErrorCode turns an error from LogSource into a code for the client.
func logErrorCode(err error, previous bool) string {
	switch {
	case errors.Is(err, cluster.ErrPodNotFound), errors.Is(err, cluster.ErrContainerNotFound), apierrors.IsNotFound(err):
		return codeNotFound
	case apierrors.IsForbidden(err):
		return codeForbidden
	case apierrors.IsBadRequest(err) && previous:
		return codeNoPrevious
	case apierrors.IsBadRequest(err):
		// "container ... is waiting to start: ContainerCreating"
		return codeWaiting
	default:
		return codeUnavailable
	}
}

// handlePodLogs streams a container log as Server-Sent Events:
//
//	event: start   (always first; the client clears its view)
//	event: line    data: {"time":"...","text":"..."}
//	event: end     (the log is complete: previous run, or container stopped)
//	event: failure data: {"error":"<code>"} (named so it does not clash
//	                                          with EventSource's own "error")
//
// Query: container (default: main container), previous=true for the last
// terminated run.
func (a *api) handlePodLogs(w http.ResponseWriter, r *http.Request) {
	ns, name := r.PathValue("namespace"), r.PathValue("name")
	q := r.URL.Query()
	container := q.Get("container")
	previous := q.Get("previous") == "true"

	sse, ok := startSSE(w, a)
	if !ok {
		return
	}
	if sse.event("start", struct{}{}) != nil {
		return
	}

	ctx := r.Context()
	rc, err := a.logs.PodLogs(ctx, ns, name, container, previous)
	if err != nil {
		code := logErrorCode(err, previous)
		if code == codeUnavailable {
			a.log.Warn("open pod log", "namespace", ns, "pod", name, "err", err)
		}
		_ = sse.event("failure", errorBody{Error: code})
		return
	}
	defer func() { _ = rc.Close() }()

	// A goroutine reads lines so the main loop can also send heartbeats
	// and notice the client leaving while the log is quiet.
	lines := make(chan logLine, 256)
	readErr := make(chan error, 1)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(rc)
		sc.Buffer(make([]byte, 64*1024), maxLogLine)
		for sc.Scan() {
			select {
			case lines <- parseLogLine(sc.Text()):
			case <-ctx.Done():
				return
			}
		}
		readErr <- sc.Err()
	}()

	heartbeat := time.NewTicker(a.heartbeat)
	defer heartbeat.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-heartbeat.C:
			if sse.comment("ping") != nil {
				return
			}
		case line, open := <-lines:
			if !open {
				var err error
				select {
				case err = <-readErr:
				default:
				}
				if err != nil && ctx.Err() == nil {
					a.log.Warn("read pod log", "namespace", ns, "pod", name, "err", err)
					_ = sse.event("failure", errorBody{Error: codeUnavailable})
					return
				}
				_ = sse.event("end", struct{}{})
				return
			}
			// Flush only when no more lines are waiting: the 500-line tail
			// arrives in a few writes instead of 500.
			if sse.write("line", line, len(lines) == 0) != nil {
				return
			}
		}
	}
}

// sseWriter writes Server-Sent Events to one response.
type sseWriter struct {
	w  http.ResponseWriter
	rc *http.ResponseController
}

// startSSE sends the event-stream headers.
func startSSE(w http.ResponseWriter, a *api) (*sseWriter, bool) {
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("Connection", "keep-alive")
	// Tells nginx-style reverse proxies not to buffer the stream.
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	// ResponseController (Go 1.20) reaches Flush through middleware
	// wrappers, where a type assertion to http.Flusher would fail.
	s := &sseWriter{w: w, rc: http.NewResponseController(w)}
	if err := s.rc.Flush(); err != nil {
		a.log.Warn("stream cannot flush", "err", err)
		return nil, false
	}
	return s, true
}

// event writes one event with a JSON payload and flushes it.
func (s *sseWriter) event(name string, v any) error {
	return s.write(name, v, true)
}

// write writes one event; json.Marshal output has no newlines, so a
// single data line is enough.
func (s *sseWriter) write(name string, v any, flush bool) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return s.raw("event: "+name+"\ndata: ", data, flush)
}

// comment writes a comment line, which EventSource ignores; used as a
// heartbeat so that proxies keep idle streams open.
func (s *sseWriter) comment(text string) error {
	return s.raw(": "+text, nil, true)
}

func (s *sseWriter) raw(prefix string, data []byte, flush bool) error {
	if _, err := io.WriteString(s.w, prefix); err != nil {
		return err
	}
	if _, err := s.w.Write(data); err != nil {
		return err
	}
	if _, err := io.WriteString(s.w, "\n\n"); err != nil {
		return err
	}
	if flush {
		return s.rc.Flush()
	}
	return nil
}
