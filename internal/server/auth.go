package server

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/bartohehe/teamkube/internal/auth"
)

// Authenticator checks the password and sessions; *auth.Service implements it.
type Authenticator interface {
	Login(addr, password string) (string, error)
	Valid(token string) bool
	Logout(token string)
}

// SessionCookie is the name of the session cookie.
const SessionCookie = "teamkube_session"

// Auth error codes.
const (
	codeUnauthorized    = "unauthorized"
	codeBadPassword     = "bad_password"
	codeTooManyAttempts = "too_many_attempts"
)

// sessionCookie builds the cookie that carries the session token.
//
//   - HttpOnly: page scripts cannot read it, so an XSS bug cannot steal it.
//   - Secure: sent only over HTTPS (browsers also accept http://localhost).
//   - SameSite=Strict: never sent on requests started by another site,
//     another layer against CSRF next to the Origin check.
func sessionCookie(token string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     SessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
}

func (a *api) token(r *http.Request) string {
	c, err := r.Cookie(SessionCookie)
	if err != nil {
		return ""
	}
	return c.Value
}

// requireSession lets a request through only with a valid session cookie.
func (a *api) requireSession(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.auth.Valid(a.token(r)) {
			writeError(w, http.StatusUnauthorized, codeUnauthorized)
			return
		}
		next(w, r)
	}
}

// handleSession: GET /api/session -> {"authenticated": bool}. The frontend
// asks it first to decide between the login screen and the panel.
func (a *api) handleSession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]bool{"authenticated": a.auth.Valid(a.token(r))})
}

// handleLogin: POST /api/login {"password": "..."}.
func (a *api) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest)
		return
	}

	addr := actor(r)
	token, err := a.auth.Login(addr, body.Password)
	var tooMany *auth.TooManyAttemptsError
	switch {
	case errors.As(err, &tooMany):
		secs := int(math.Ceil(tooMany.RetryAfter.Seconds()))
		a.log.Warn("login blocked", "addr", addr, "retryAfter", secs)
		w.Header().Set("Retry-After", strconv.Itoa(secs))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": codeTooManyAttempts, "retryAfter": secs})
		return
	case errors.Is(err, auth.ErrBadPassword):
		a.log.Warn("login failed", "addr", addr)
		writeError(w, http.StatusUnauthorized, codeBadPassword)
		return
	case err != nil:
		a.log.Error("login", "err", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}

	a.log.Info("login", "addr", addr)
	http.SetCookie(w, sessionCookie(token, int(auth.MaxAge.Seconds())))
	w.WriteHeader(http.StatusNoContent)
}

// handleLogout: POST /api/logout. Ends the session and clears the cookie.
func (a *api) handleLogout(w http.ResponseWriter, r *http.Request) {
	if t := a.token(r); t != "" {
		a.auth.Logout(t)
	}
	http.SetCookie(w, sessionCookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

// securityHeaders sets headers that make the browser stricter:
//   - Content-Security-Policy: only the panel's own scripts, styles, fonts
//     and API (inline style attributes are allowed for bar widths and
//     portrait colors); frame-ancestors 'none' forbids embedding the panel
//     in another page, which stops clickjacking on its destructive buttons.
//   - X-Content-Type-Options, Referrer-Policy: no MIME sniffing, and
//     clicked application links do not learn the panel's address.
func securityHeaders(next http.Handler) http.Handler {
	const csp = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
		"frame-ancestors 'none'; base-uri 'none'; form-action 'self'; object-src 'none'"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}
