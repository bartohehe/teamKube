package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"

	"github.com/bartohehe/teamkube/internal/actions"
)

// Actions runs write operations; *actions.Service implements it.
type Actions interface {
	Revive(ctx context.Context, actor, namespace, name string, allowOrphan bool) (actions.Result, error)
	Restart(ctx context.Context, actor, namespace, key string) (actions.Result, error)
	Dismiss(ctx context.Context, actor, namespace, key, confirm string) (actions.Result, error)
	Renew(ctx context.Context, actor, namespace, name string) (actions.Result, error)
}

// Request guard error codes.
const (
	codeBadOrigin      = "bad_origin"
	codeBadContentType = "bad_content_type"
	codeBadRequest     = "bad_request"
)

// maxActionBody caps action request bodies; they are tiny JSON objects.
const maxActionBody = 4 << 10

// actionErrorBody is the JSON of a failed action.
type actionErrorBody struct {
	Error   string   `json:"error"`
	Changed []string `json:"changed"`
}

// statusOf maps an action error code to an HTTP status.
var statusOf = map[string]int{
	actions.CodeNotFound:    http.StatusNotFound,
	actions.CodeForbidden:   http.StatusForbidden,
	actions.CodeConflict:    http.StatusConflict,
	actions.CodeOrphan:      http.StatusConflict,
	actions.CodeNoWorkloads: http.StatusConflict,
	actions.CodeConfirm:     http.StatusUnprocessableEntity,
	actions.CodeNotReady:    http.StatusServiceUnavailable,
	actions.CodeUnavailable: http.StatusBadGateway,
}

// guardWrite protects state-changing endpoints against cross-site requests.
//
// A page on another site can make the browser send a POST to the panel
// (CSRF). Two checks stop that:
//   - Origin: browsers always send it on a POST; it must match the host the
//     panel is served from. Requests without Origin (curl) are not from a
//     browser and pass.
//   - Content-Type application/json: an HTML form cannot send it, and a
//     script on another origin cannot either without a CORS preflight,
//     which the panel never approves.
func guardWrite(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || u.Host != r.Host {
				writeError(w, http.StatusForbidden, codeBadOrigin)
				return
			}
		}
		mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mt != "application/json" {
			writeError(w, http.StatusUnsupportedMediaType, codeBadContentType)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxActionBody)
		next(w, r)
	}
}

// decodeBody reads a JSON body into v. An empty body leaves v unchanged.
func decodeBody(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

// actor identifies who sent the request, for the audit log. Until login
// exists (milestone 4) it is the client IP address.
func actor(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (a *api) writeAction(w http.ResponseWriter, res actions.Result, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err == nil {
		_ = json.NewEncoder(w).Encode(res)
		return
	}

	code := actions.CodeOf(err)
	status, ok := statusOf[code]
	if !ok {
		status = http.StatusInternalServerError
	}
	if code == actions.CodeUnavailable {
		a.log.Error("action failed", "err", err)
	}
	body := actionErrorBody{Error: code, Changed: []string{}}
	var ae *actions.Error
	if errors.As(err, &ae) && ae.Changed != nil {
		body.Changed = ae.Changed
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// handleRevive: POST /api/pods/{namespace}/{name}/revive {"allowOrphan": bool}
func (a *api) handleRevive(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AllowOrphan bool `json:"allowOrphan"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest)
		return
	}
	res, err := a.actions.Revive(r.Context(), actor(r), r.PathValue("namespace"), r.PathValue("name"), body.AllowOrphan)
	a.writeAction(w, res, err)
}

// handleRestart: POST /api/apps/{namespace}/{key}/restart {}
func (a *api) handleRestart(w http.ResponseWriter, r *http.Request) {
	var body struct{}
	if err := decodeBody(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest)
		return
	}
	res, err := a.actions.Restart(r.Context(), actor(r), r.PathValue("namespace"), r.PathValue("key"))
	a.writeAction(w, res, err)
}

// handleDismiss: POST /api/apps/{namespace}/{key}/dismiss {"confirm": "<namespace>"}
func (a *api) handleDismiss(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Confirm string `json:"confirm"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest)
		return
	}
	res, err := a.actions.Dismiss(r.Context(), actor(r), r.PathValue("namespace"), r.PathValue("key"), body.Confirm)
	a.writeAction(w, res, err)
}

// handleRenew: POST /api/certificates/{namespace}/{name}/renew {}
func (a *api) handleRenew(w http.ResponseWriter, r *http.Request) {
	var body struct{}
	if err := decodeBody(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, codeBadRequest)
		return
	}
	res, err := a.actions.Renew(r.Context(), actor(r), r.PathValue("namespace"), r.PathValue("name"))
	a.writeAction(w, res, err)
}
