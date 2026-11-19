package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bartohehe/teamkube/internal/actions"
	"github.com/bartohehe/teamkube/internal/live"
)

// fakeActions records calls and returns a fixed error.
type fakeActions struct {
	err  error
	call string
}

var at = time.Date(2026, 11, 17, 21, 40, 0, 0, time.UTC)

func (f *fakeActions) Revive(_ context.Context, actor, ns, name string, allowOrphan bool) (actions.Result, error) {
	f.call = fmt.Sprintf("revive %s/%s orphan=%v by %s", ns, name, allowOrphan, actor)
	return actions.Result{At: at, Changed: []string{"pod/" + name}}, f.err
}

func (f *fakeActions) Restart(_ context.Context, actor, ns, key string) (actions.Result, error) {
	f.call = fmt.Sprintf("restart %s/%s by %s", ns, key, actor)
	return actions.Result{At: at, Changed: []string{"deployment/a"}}, f.err
}

func (f *fakeActions) Dismiss(_ context.Context, actor, ns, key, confirm string) (actions.Result, error) {
	f.call = fmt.Sprintf("dismiss %s/%s confirm=%q by %s", ns, key, confirm, actor)
	return actions.Result{At: at, Changed: []string{"deployment/a"}}, f.err
}

func TestActionEndpoints(t *testing.T) {
	const host = "panel.home.arpa"

	tests := []struct {
		name        string
		method      string
		path        string
		body        string
		contentType string
		origin      string
		err         error
		wantStatus  int
		wantBody    string
		wantCall    string
	}{
		{
			name: "revive", path: "/api/pods/logiq/api-0/revive", body: `{}`,
			wantStatus: 200, wantBody: `{"at":"2026-11-17T21:40:00Z","changed":["pod/api-0"]}`,
			wantCall: "revive logiq/api-0 orphan=false by 192.0.2.1",
		},
		{
			name: "revive orphan, same origin", path: "/api/pods/logiq/debug/revive", body: `{"allowOrphan":true}`, origin: "https://" + host,
			wantStatus: 200, wantCall: "revive logiq/debug orphan=true by 192.0.2.1",
		},
		{
			name: "restart without body", path: "/api/apps/logiq/logiq/restart", body: ``,
			wantStatus: 200, wantCall: "restart logiq/logiq by 192.0.2.1",
		},
		{
			name: "dismiss", path: "/api/apps/logiq/logiq/dismiss", body: `{"confirm":"logiq"}`,
			wantStatus: 200, wantCall: `dismiss logiq/logiq confirm="logiq" by 192.0.2.1`,
		},
		{
			name: "action error with partial changes", path: "/api/apps/logiq/logiq/dismiss", body: `{"confirm":"logiq"}`,
			err:        &actions.Error{Code: actions.CodeForbidden, Changed: []string{"deployment/a"}},
			wantStatus: 403, wantBody: `{"error":"forbidden","changed":["deployment/a"]}`,
			wantCall: `dismiss logiq/logiq confirm="logiq" by 192.0.2.1`,
		},
		{
			name: "confirm mismatch", path: "/api/apps/logiq/logiq/dismiss", body: `{"confirm":"x"}`,
			err: &actions.Error{Code: actions.CodeConfirm}, wantStatus: 422, wantBody: `"error":"confirm_mismatch"`,
			wantCall: `dismiss logiq/logiq confirm="x" by 192.0.2.1`,
		},
		{
			name: "cross-site request", path: "/api/apps/logiq/logiq/dismiss", body: `{"confirm":"logiq"}`, origin: "https://evil.example",
			wantStatus: 403, wantBody: `"error":"bad_origin"`,
		},
		{
			name: "form post", path: "/api/pods/logiq/api-0/revive", body: `allowOrphan=true`, contentType: "application/x-www-form-urlencoded",
			wantStatus: 415, wantBody: `"error":"bad_content_type"`,
		},
		{
			name: "unknown field", path: "/api/pods/logiq/api-0/revive", body: `{"force":true}`,
			wantStatus: 400, wantBody: `"error":"bad_request"`,
		},
		{
			name: "GET is not an action", method: http.MethodGet, path: "/api/pods/logiq/api-0/revive",
			wantStatus: 404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fa := &fakeActions{err: tt.err}
			h := New(Options{Auth: allowAll{}, Logger: discard, UI: fstest.MapFS{}, Snapshots: live.NewHub(), Actions: fa})

			method := tt.method
			if method == "" {
				method = http.MethodPost
			}
			req := httptest.NewRequestWithContext(t.Context(), method, "http://"+host+tt.path, strings.NewReader(tt.body))
			ct := tt.contentType
			if ct == "" {
				ct = "application/json"
			}
			req.Header.Set("Content-Type", ct)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.wantStatus, rec.Body)
			}
			if tt.wantBody != "" && !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body = %s, want it to contain %s", rec.Body, tt.wantBody)
			}
			if fa.call != tt.wantCall {
				t.Errorf("call = %q, want %q", fa.call, tt.wantCall)
			}
		})
	}
}

func (f *fakeActions) Renew(_ context.Context, actor, ns, name string) (actions.Result, error) {
	f.call = fmt.Sprintf("renew %s/%s by %s", ns, name, actor)
	return actions.Result{At: at, Changed: []string{"certificate/" + name}}, f.err
}

func TestRenewEndpoint(t *testing.T) {
	fa := &fakeActions{}
	h := New(Options{Auth: allowAll{}, Logger: discard, UI: fstest.MapFS{}, Snapshots: live.NewHub(), Actions: fa})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/certificates/courses/kursy-tls/renew", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || fa.call != "renew courses/kursy-tls by 192.0.2.1" {
		t.Errorf("status %d, call %q", rec.Code, fa.call)
	}
}
