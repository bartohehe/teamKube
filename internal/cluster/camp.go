package cluster

import (
	"log/slog"
	"time"

	eventsv1 "k8s.io/api/events/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/bartohehe/teamkube/internal/party"
)

var everything = labels.Everything()

// convertEvents reduces events.k8s.io/v1 Events for the log.
//
// The time of an event lives in different fields depending on who wrote
// it: eventTime (new API), the series' last observation (repeated events)
// or the deprecated lastTimestamp (events written through core/v1).
func convertEvents(events []*eventsv1.Event) []party.Event {
	out := make([]party.Event, 0, len(events))
	for _, e := range events {
		at := e.EventTime.Time
		count := int32(1)
		if e.Series != nil {
			at = e.Series.LastObservedTime.Time
			count = e.Series.Count
		} else if e.DeprecatedCount > 1 {
			count = e.DeprecatedCount
		}
		if !e.DeprecatedLastTimestamp.IsZero() && e.DeprecatedLastTimestamp.After(at) {
			at = e.DeprecatedLastTimestamp.Time
		}
		if at.IsZero() {
			at = e.CreationTimestamp.Time
		}
		out = append(out, party.Event{
			At: at, Type: e.Type, Reason: e.Reason, Note: e.Note, Count: count,
			Kind: e.Regarding.Kind, Namespace: e.Regarding.Namespace, Name: e.Regarding.Name,
		})
	}
	return out
}

// certificateSpec and certificateStatus are the cert-manager fields the
// map needs, decoded from unstructured objects (no cert-manager Go module).
type certificateSpec struct {
	SecretName string   `json:"secretName"`
	DNSNames   []string `json:"dnsNames"`
}

type certificateStatus struct {
	NotAfter   *string `json:"notAfter"`
	Conditions []struct {
		Type   string `json:"type"`
		Status string `json:"status"`
		Reason string `json:"reason"`
	} `json:"conditions"`
}

// certificates converts cert-manager Certificates.
func certificates(objs []runtime.Object, log *slog.Logger) []party.Certificate {
	out := make([]party.Certificate, 0, len(objs))
	for _, obj := range objs {
		u, ok := obj.(*unstructured.Unstructured)
		if !ok {
			continue
		}
		var spec certificateSpec
		var status certificateStatus
		if err := decodeField(u, "spec", &spec); err != nil {
			log.Warn("cannot read Certificate", "namespace", u.GetNamespace(), "name", u.GetName(), "err", err)
			continue
		}
		_ = decodeField(u, "status", &status) // a new Certificate has no status yet

		c := party.Certificate{Namespace: u.GetNamespace(), Name: u.GetName(), SecretName: spec.SecretName, DNSNames: spec.DNSNames}
		if status.NotAfter != nil {
			if t, err := time.Parse(time.RFC3339, *status.NotAfter); err == nil {
				c.NotAfter = &t
			}
		}
		for _, cond := range status.Conditions {
			if cond.Type == "Ready" {
				c.Ready, c.ReadyReason = cond.Status, cond.Reason
			}
		}
		out = append(out, c)
	}
	return out
}

// decodeField converts one top-level field of an unstructured object.
func decodeField(u *unstructured.Unstructured, field string, out any) error {
	m, found, err := unstructured.NestedMap(u.Object, field)
	if err != nil || !found {
		return err
	}
	return runtime.DefaultUnstructuredConverter.FromUnstructured(m, out)
}

// Certificate returns a cert-manager Certificate from the cache, for
// Odnów ochronę. It returns an error when cert-manager is not installed.
func (c *Cluster) Certificate(namespace, name string) (*unstructured.Unstructured, error) {
	if c.certs == nil {
		return nil, errNoCertManager
	}
	obj, err := c.certs.ByNamespace(namespace).Get(name)
	if err != nil {
		return nil, err
	}
	u, ok := obj.(*unstructured.Unstructured)
	if !ok {
		return nil, errNoCertManager
	}
	return u, nil
}

// errNoCertManager is returned by Certificate without cert-manager; the
// actions package reports it as "not found".
var errNoCertManager = apierrors.NewNotFound(CertificatesGVR.GroupResource(), "")
