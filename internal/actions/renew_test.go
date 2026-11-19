package actions

import (
	"io"
	"log/slog"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/bartohehe/teamkube/internal/audit"
)

func cert(conditions ...any) *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "cert-manager.io/v1",
		"kind":       "Certificate",
		"metadata":   map[string]any{"namespace": "courses", "name": "kursy-tls", "generation": int64(3), "resourceVersion": "42"},
		"spec":       map[string]any{"secretName": "kursy-tls"},
		"status":     map[string]any{"conditions": conditions, "notAfter": "2026-11-25T10:00:00Z"},
	}}
}

var ready = map[string]any{"type": "Ready", "status": "True", "reason": "Ready", "lastTransitionTime": "2026-08-27T10:00:00Z"}

func TestRenewPatch(t *testing.T) {
	tests := []struct {
		name     string
		cert     *unstructured.Unstructured
		wantTime string
	}{
		{name: "adds Issuing, keeps Ready", cert: cert(ready), wantTime: "2026-11-17T21:40:00Z"},
		{
			name:     "already issuing: transition time stays",
			cert:     cert(ready, map[string]any{"type": "Issuing", "status": "True", "lastTransitionTime": "2026-11-17T20:00:00Z"}),
			wantTime: "2026-11-17T20:00:00Z",
		},
		{
			name:     "issuing was False: new transition time",
			cert:     cert(ready, map[string]any{"type": "Issuing", "status": "False", "lastTransitionTime": "2026-11-01T00:00:00Z"}),
			wantTime: "2026-11-17T21:40:00Z",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := renewPatch(tt.cert, now)
			if err != nil {
				t.Fatal(err)
			}
			patch := &unstructured.Unstructured{}
			if err := patch.UnmarshalJSON(append([]byte(`{"apiVersion":"v1","kind":"X",`), data[1:]...)); err != nil {
				t.Fatalf("patch %s: %v", data, err)
			}
			if rv, _, _ := unstructured.NestedString(patch.Object, "metadata", "resourceVersion"); rv != "42" {
				t.Errorf("resourceVersion = %q, want 42 (optimistic lock)", rv)
			}
			conds, _, _ := unstructured.NestedSlice(patch.Object, "status", "conditions")
			if len(conds) != 2 {
				t.Fatalf("conditions = %v", conds)
			}
			if conds[0].(map[string]any)["type"] != "Ready" {
				t.Errorf("Ready condition lost: %v", conds)
			}
			issuing := conds[1].(map[string]any)
			want := map[string]any{
				"type": "Issuing", "status": "True", "reason": "ManuallyTriggered",
				"message": "Certificate re-issuance manually triggered", "lastTransitionTime": tt.wantTime,
				"observedGeneration": int64(3),
			}
			for k, v := range want {
				if issuing[k] != v {
					t.Errorf("%s = %v, want %v", k, issuing[k], v)
				}
			}
		})
	}
}

func TestRenew(t *testing.T) {
	c := cert(ready)
	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{certificatesGVR: "CertificateList"}, c.DeepCopy())
	log := audit.New(slog.New(slog.NewTextHandler(io.Discard, nil)))
	s := New(fake.NewClientset(), dyn, &stubCache{certs: []*unstructured.Unstructured{c}}, log, func() time.Time { return now })

	res, err := s.Renew(t.Context(), "me", "courses", "kursy-tls")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Changed) != 1 || res.Changed[0] != "certificate/kursy-tls" {
		t.Errorf("result = %+v", res)
	}

	got, err := dyn.Resource(certificatesGVR).Namespace("courses").Get(t.Context(), "kursy-tls", metav1.GetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	conds, _, _ := unstructured.NestedSlice(got.Object, "status", "conditions")
	found := false
	for _, c := range conds {
		if m := c.(map[string]any); m["type"] == "Issuing" && m["status"] == "True" && m["reason"] == "ManuallyTriggered" {
			found = true
		}
	}
	if !found {
		t.Errorf("Issuing condition not set: %v", conds)
	}
	if e := log.Entries()[0]; e.Action != audit.ActionRenew || !e.OK || e.Target != "certificate/kursy-tls" {
		t.Errorf("audit = %+v", e)
	}

	_, err = s.Renew(t.Context(), "me", "courses", "nope")
	if CodeOf(err) != CodeNotFound {
		t.Errorf("unknown certificate: %v", err)
	}
}
