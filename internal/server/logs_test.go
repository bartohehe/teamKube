package server

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/bartohehe/teamkube/internal/cluster"
	"github.com/bartohehe/teamkube/internal/live"
)

func TestParseLogLine(t *testing.T) {
	tests := []struct {
		in   string
		want logLine
	}{
		{"2026-11-17T21:52:04.123456789Z starting logiq-api on :8080", logLine{Time: "2026-11-17T21:52:04.123456789Z", Text: "starting logiq-api on :8080"}},
		{"2026-11-17T21:52:04Z panic: boom\r", logLine{Time: "2026-11-17T21:52:04Z", Text: "panic: boom"}},
		{"2026-11-17T21:52:04Z ", logLine{Time: "2026-11-17T21:52:04Z", Text: ""}},
		{"no timestamp here", logLine{Text: "no timestamp here"}},
		{"", logLine{}},
	}
	for _, tt := range tests {
		if got := parseLogLine(tt.in); got != tt.want {
			t.Errorf("parseLogLine(%q) = %+v, want %+v", tt.in, got, tt.want)
		}
	}
}

func TestLogErrorCode(t *testing.T) {
	gr := schema.GroupResource{Resource: "pods"}
	tests := []struct {
		name     string
		err      error
		previous bool
		want     string
	}{
		{"pod gone", cluster.ErrPodNotFound, false, codeNotFound},
		{"container gone", fmt.Errorf("wrap: %w", cluster.ErrContainerNotFound), false, codeNotFound},
		{"api not found", apierrors.NewNotFound(gr, "x"), false, codeNotFound},
		{"rbac", apierrors.NewForbidden(gr, "x", fmt.Errorf("no")), false, codeForbidden},
		{"waiting", apierrors.NewBadRequest("container app is waiting to start"), false, codeWaiting},
		{"no previous run", apierrors.NewBadRequest("previous terminated container not found"), true, codeNoPrevious},
		{"other", fmt.Errorf("connection reset"), false, codeUnavailable},
		{"not ready", ErrNotReady, false, codeUnavailable},
	}
	for _, tt := range tests {
		if got := logErrorCode(tt.err, tt.previous); got != tt.want {
			t.Errorf("%s: logErrorCode() = %q, want %q", tt.name, got, tt.want)
		}
	}
}

// fakeLogs returns a fixed log, or an error, and records the request.
type fakeLogs struct {
	body string
	err  error
	got  string
}

func (f *fakeLogs) PodLogs(_ context.Context, ns, name, container string, previous bool) (io.ReadCloser, error) {
	f.got = fmt.Sprintf("%s/%s container=%q previous=%v", ns, name, container, previous)
	if f.err != nil {
		return nil, f.err
	}
	return io.NopCloser(strings.NewReader(f.body)), nil
}

// readEvents reads a whole SSE response into "event data" strings.
func readEvents(t *testing.T, url string) []string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	var events []string
	var name string
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			events = append(events, name+" "+strings.TrimPrefix(line, "data: "))
		}
	}
	return events
}

func TestPodLogsStream(t *testing.T) {
	tests := []struct {
		name  string
		logs  *fakeLogs
		query string
		want  []string
		req   string
	}{
		{
			name: "lines then end",
			logs: &fakeLogs{body: "2026-11-17T21:52:04Z starting\n2026-11-17T21:52:06Z panic: boom\n"},
			want: []string{
				"start {}",
				`line {"time":"2026-11-17T21:52:04Z","text":"starting"}`,
				`line {"time":"2026-11-17T21:52:06Z","text":"panic: boom"}`,
				"end {}",
			},
			req: `logiq/api-0 container="" previous=false`,
		},
		{
			name:  "previous run of a named container",
			logs:  &fakeLogs{body: "no stamp\n"},
			query: "?container=app&previous=true",
			want:  []string{"start {}", `line {"time":"","text":"no stamp"}`, "end {}"},
			req:   `logiq/api-0 container="app" previous=true`,
		},
		{
			name: "error code",
			logs: &fakeLogs{err: apierrors.NewBadRequest("container app is waiting to start")},
			want: []string{"start {}", `failure {"error":"waiting"}`},
			req:  `logiq/api-0 container="" previous=false`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(New(Options{Auth: allowAll{}, Logger: discard, UI: fstest.MapFS{}, Snapshots: live.NewHub(), Logs: tt.logs}))
			defer srv.Close()

			got := readEvents(t, srv.URL+"/api/pods/logiq/api-0/logs"+tt.query)
			if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("events:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
			if tt.logs.got != tt.req {
				t.Errorf("request = %s, want %s", tt.logs.got, tt.req)
			}
		})
	}
}
