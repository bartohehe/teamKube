package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bartohehe/teamkube/internal/auth"
	"github.com/bartohehe/teamkube/internal/live"
)

// stubAuth accepts one password and one token.
type stubAuth struct {
	blocked   bool
	loggedOut string
}

func (s *stubAuth) Login(_, password string) (string, error) {
	if s.blocked {
		return "", &auth.TooManyAttemptsError{RetryAfter: 90*time.Second + 300*time.Millisecond}
	}
	if password != "zielony smok" {
		return "", auth.ErrBadPassword
	}
	return "good-token", nil
}

func (s *stubAuth) Valid(token string) bool { return token == "good-token" }
func (s *stubAuth) Logout(token string)     { s.loggedOut = token }

func TestAuthFlow(t *testing.T) {
	hub := live.NewHub()
	hub.Publish([]byte(`{"apps":[]}`))

	tests := []struct {
		name       string
		blocked    bool
		method     string
		path       string
		body       string
		cookie     string
		wantStatus int
		wantBody   string
		check      func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{name: "session without cookie", method: "GET", path: "/api/session", wantStatus: 200, wantBody: `{"authenticated":false}`},
		{name: "session with cookie", method: "GET", path: "/api/session", cookie: "good-token", wantStatus: 200, wantBody: `{"authenticated":true}`},
		{name: "snapshot needs a session", method: "GET", path: "/api/snapshot", wantStatus: 401, wantBody: `"error":"unauthorized"`},
		{name: "snapshot with a forged cookie", method: "GET", path: "/api/snapshot", cookie: "forged", wantStatus: 401},
		{name: "snapshot with a session", method: "GET", path: "/api/snapshot", cookie: "good-token", wantStatus: 200},
		{name: "logs need a session", method: "GET", path: "/api/pods/a/b/logs", wantStatus: 401},
		{name: "stream needs a session", method: "GET", path: "/api/stream", wantStatus: 401},
		{name: "actions need a session", method: "POST", path: "/api/pods/a/b/revive", body: `{}`, wantStatus: 401},
		{name: "probes stay open", method: "GET", path: "/readyz", wantStatus: 200},
		{name: "frontend stays open", method: "GET", path: "/", wantStatus: 200},
		{
			name: "login", method: "POST", path: "/api/login", body: `{"password":"zielony smok"}`, wantStatus: 204,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				c := rec.Result().Cookies()
				if len(c) != 1 {
					t.Fatalf("cookies = %v", c)
				}
				got := c[0]
				if got.Name != SessionCookie || got.Value != "good-token" || !got.HttpOnly || !got.Secure ||
					got.SameSite != http.SameSiteStrictMode || got.Path != "/" || got.MaxAge != int(auth.MaxAge.Seconds()) {
					t.Errorf("cookie = %+v", got)
				}
			},
		},
		{name: "wrong password", method: "POST", path: "/api/login", body: `{"password":"x"}`, wantStatus: 401, wantBody: `"error":"bad_password"`},
		{
			name: "too many attempts", blocked: true, method: "POST", path: "/api/login", body: `{"password":"zielony smok"}`,
			wantStatus: 429, wantBody: `"retryAfter":91`,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				if got := rec.Header().Get("Retry-After"); got != "91" {
					t.Errorf("Retry-After = %q", got)
				}
			},
		},
		{
			name: "logout clears the cookie", method: "POST", path: "/api/logout", body: `{}`, cookie: "good-token", wantStatus: 204,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				c := rec.Result().Cookies()
				if len(c) != 1 || c[0].MaxAge >= 0 || c[0].Value != "" {
					t.Errorf("cookies = %+v", c)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sa := &stubAuth{blocked: tt.blocked}
			ui := fstest.MapFS{"index.html": {Data: []byte("<!doctype html>")}}
			h := New(Options{Logger: discard, UI: ui, Snapshots: hub, Actions: &fakeActions{}, Auth: sa})

			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, strings.NewReader(tt.body))
			if tt.method == "POST" {
				req.Header.Set("Content-Type", "application/json")
			}
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: SessionCookie, Value: tt.cookie})
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.wantStatus, rec.Body)
			}
			if tt.wantBody != "" && !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body = %s, want %s", rec.Body, tt.wantBody)
			}
			if tt.check != nil {
				tt.check(t, rec)
			}
		})
	}
}

func TestLoginRejectsCrossSite(t *testing.T) {
	h := New(Options{Logger: discard, UI: fstest.MapFS{}, Snapshots: live.NewHub(), Auth: &stubAuth{}})
	req := httptest.NewRequestWithContext(t.Context(), "POST", "http://panel.home.arpa/api/login", strings.NewReader(`{"password":"zielony smok"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || len(rec.Result().Cookies()) != 0 {
		t.Errorf("status = %d, cookies = %v", rec.Code, rec.Result().Cookies())
	}
}

func TestSecurityHeaders(t *testing.T) {
	h := New(Options{Logger: discard, UI: fstest.MapFS{}, Snapshots: live.NewHub(), Auth: &stubAuth{}})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), "GET", "/healthz", nil))

	csp := rec.Header().Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'self'", "frame-ancestors 'none'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP %q lacks %q", csp, want)
		}
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("headers = %v", rec.Header())
	}
}
