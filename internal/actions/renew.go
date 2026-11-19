package actions

import (
	"context"
	"encoding/json"
	"time"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/bartohehe/teamkube/internal/audit"
)

// certificatesGVR is cert-manager's Certificate.
var certificatesGVR = schema.GroupVersionResource{Group: "cert-manager.io", Version: "v1", Resource: "certificates"}

// The condition `cmctl renew` sets (cert-manager/cmctl, pkg/renew).
const (
	conditionIssuing      = "Issuing"
	reasonManuallyTrigger = "ManuallyTriggered"
	messageManualTrigger  = "Certificate re-issuance manually triggered"
)

// Renew forces cert-manager to issue a certificate again, as
// `cmctl renew` does: it sets the Issuing condition to True with reason
// ManuallyTriggered, and cert-manager's issuing controller takes it from
// there.
//
// cmctl replaces the whole status (UpdateStatus). The panel may only
// patch certificates/status, so it sends a JSON merge patch with the full
// conditions list (merge patches replace lists) and the resourceVersion it
// read: if cert-manager changed the status in the meantime, the API server
// answers 409 Conflict instead of losing that change.
func (s *Service) Renew(ctx context.Context, actor, namespace, name string) (Result, error) {
	at := s.now()
	entry := audit.Entry{At: at, Action: audit.ActionRenew, Namespace: namespace, Target: "certificate/" + name, Actor: actor}

	res, err := func() (Result, error) {
		if s.dyn == nil {
			return Result{}, &Error{Code: CodeNotFound}
		}
		cert, err := s.cache.Certificate(namespace, name)
		if err != nil {
			return Result{}, wrap(err)
		}
		patch, err := renewPatch(cert, at)
		if err != nil {
			return Result{}, err
		}
		_, err = s.dyn.Resource(certificatesGVR).Namespace(namespace).
			Patch(ctx, name, types.MergePatchType, patch, metav1.PatchOptions{FieldManager: fieldManager}, "status")
		if err != nil {
			return Result{}, wrap(err)
		}
		return Result{At: at, Changed: []string{"certificate/" + name}}, nil
	}()

	s.record(entry, res, err)
	return res, err
}

// renewPatch builds the status patch for Renew.
func renewPatch(cert *unstructured.Unstructured, now time.Time) ([]byte, error) {
	existing, _, err := unstructured.NestedSlice(cert.Object, "status", "conditions")
	if err != nil {
		return nil, err
	}

	issuing := map[string]any{
		"type":               conditionIssuing,
		"status":             "True",
		"reason":             reasonManuallyTrigger,
		"message":            messageManualTrigger,
		"lastTransitionTime": now.UTC().Format(time.RFC3339),
		"observedGeneration": cert.GetGeneration(),
	}
	conditions := make([]any, 0, len(existing)+1)
	for _, c := range existing {
		m, ok := c.(map[string]any)
		if !ok {
			continue
		}
		if m["type"] == conditionIssuing {
			// Like cert-manager's SetCertificateCondition: the transition
			// time only changes when the status does.
			if m["status"] == "True" && m["lastTransitionTime"] != nil {
				issuing["lastTransitionTime"] = m["lastTransitionTime"]
			}
			continue
		}
		conditions = append(conditions, m)
	}
	conditions = append(conditions, issuing)

	return json.Marshal(map[string]any{
		"metadata": map[string]any{"resourceVersion": cert.GetResourceVersion()},
		"status":   map[string]any{"conditions": conditions},
	})
}
