// Package actions performs the write operations of the panel: Wskrześ
// (delete a pod), Odnów siły (rollout restart) and Odpraw z drużyny
// (delete the workloads of a character).
//
// Every call is checked against the informer cache first, then executed
// with the API client, and always recorded in the audit log, whether it
// succeeded or not.
package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"

	"github.com/bartohehe/teamkube/internal/audit"
	"github.com/bartohehe/teamkube/internal/party"
)

// Cache answers questions from the informer cache. *cluster.Cluster
// implements it.
type Cache interface {
	// Pod returns a pod, or an error for which apierrors.IsNotFound holds.
	Pod(namespace, name string) (*corev1.Pod, error)
	// Workloads returns the workloads of the character namespace/key.
	Workloads(namespace, key string) ([]party.Workload, error)
	// Certificate returns a cert-manager Certificate.
	Certificate(namespace, name string) (*unstructured.Unstructured, error)
}

// ErrNotReady means the cluster connection is not established yet.
var ErrNotReady = errors.New("cluster not ready")

// Error codes, phrased by the frontend.
const (
	CodeNotFound    = "not_found"        // pod or character is gone
	CodeForbidden   = "forbidden"        // RBAC denied the request
	CodeConflict    = "conflict"         // the pod was replaced meanwhile
	CodeOrphan      = "orphan"           // pod without owner, not confirmed
	CodeConfirm     = "confirm_mismatch" // typed namespace does not match
	CodeNoWorkloads = "no_workloads"     // nothing to restart or delete
	CodeNotReady    = "not_ready"        // cluster not connected yet
	CodeUnavailable = "unavailable"      // API server error; retry later
)

// Error is an action failure with a code for the client. Changed lists
// objects already changed before the failure (whole-app actions).
type Error struct {
	Code    string
	Changed []string
	Err     error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Err.Error()
	}
	return e.Code
}

func (e *Error) Unwrap() error { return e.Err }

// Result is what a successful action reports.
type Result struct {
	// At is when the action was executed (server clock).
	At time.Time `json:"at"`
	// Changed lists the objects changed, e.g. "deployment/logiq-api".
	Changed []string `json:"changed"`
}

// AnnotationRestartedAt is what `kubectl rollout restart` sets on the pod
// template. Changing the template makes the controller roll out new pods
// one by one, following the workload's update strategy.
const AnnotationRestartedAt = "kubectl.kubernetes.io/restartedAt"

// fieldManager names the panel in managedFields of patched objects.
const fieldManager = "teamkube"

// Service runs actions.
type Service struct {
	client kubernetes.Interface
	dyn    dynamic.Interface
	cache  Cache
	audit  *audit.Log
	now    func() time.Time
}

// New returns a Service. dyn (for cert-manager) and now may be nil.
func New(client kubernetes.Interface, dyn dynamic.Interface, cache Cache, log *audit.Log, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{client: client, dyn: dyn, cache: cache, audit: log, now: now}
}

// Revive deletes a pod so that its controller creates a new one.
//
// A pod without a controller would not come back; that needs
// allowOrphan, which the UI sends only after a warning dialog.
func (s *Service) Revive(ctx context.Context, actor, namespace, name string, allowOrphan bool) (Result, error) {
	at := s.now()
	entry := audit.Entry{At: at, Action: audit.ActionRevive, Namespace: namespace, Target: name, Actor: actor}

	res, err := func() (Result, error) {
		pod, err := s.cache.Pod(namespace, name)
		if err != nil {
			return Result{}, wrap(err)
		}
		entry.App = party.AppID(namespace, party.GroupKey(namespace, pod.Labels))
		if metav1.GetControllerOfNoCopy(&pod.ObjectMeta) == nil && !allowOrphan {
			return Result{}, &Error{Code: CodeOrphan}
		}

		// The UID precondition makes the API server refuse the delete if
		// the name now belongs to a different pod, e.g. a StatefulSet pod
		// that was already recreated under the same name.
		uid := pod.UID
		opts := metav1.DeleteOptions{Preconditions: &metav1.Preconditions{UID: &uid}}
		if err := s.client.CoreV1().Pods(namespace).Delete(ctx, name, opts); err != nil {
			return Result{}, wrap(err)
		}
		return Result{At: at, Changed: []string{"pod/" + name}}, nil
	}()

	s.record(entry, res, err)
	return res, err
}

// Restart does what `kubectl rollout restart` does for every Deployment,
// StatefulSet and DaemonSet of a character.
func (s *Service) Restart(ctx context.Context, actor, namespace, key string) (Result, error) {
	at := s.now()
	entry := audit.Entry{At: at, Action: audit.ActionRestart, Namespace: namespace, App: party.AppID(namespace, key), Actor: actor}

	res, err := func() (Result, error) {
		workloads, err := s.cache.Workloads(namespace, key)
		if err != nil {
			return Result{}, wrap(err)
		}
		var targets []party.Workload
		for _, w := range workloads {
			if w.Kind.Restartable() {
				targets = append(targets, w)
			}
		}
		if len(targets) == 0 {
			return Result{}, &Error{Code: CodeNoWorkloads}
		}

		patch, err := restartPatch(at)
		if err != nil {
			return Result{}, err
		}
		res := Result{At: at, Changed: []string{}}
		for _, w := range targets {
			if err := s.patch(ctx, w, patch); err != nil {
				return res, withChanged(wrap(err), res.Changed)
			}
			res.Changed = append(res.Changed, ref(w))
		}
		return res, nil
	}()

	s.record(entry, res, err)
	return res, err
}

// Dismiss deletes every Deployment, StatefulSet, DaemonSet and CronJob of a
// character. PVCs, Secrets, ConfigMaps and the namespace stay.
//
// confirm must equal the namespace: the UI asks the user to type it, and
// the server checks it again so that a stray request cannot delete apps.
func (s *Service) Dismiss(ctx context.Context, actor, namespace, key, confirm string) (Result, error) {
	at := s.now()
	entry := audit.Entry{At: at, Action: audit.ActionDismiss, Namespace: namespace, App: party.AppID(namespace, key), Actor: actor}

	res, err := func() (Result, error) {
		if strings.TrimSpace(confirm) != namespace {
			return Result{}, &Error{Code: CodeConfirm}
		}
		workloads, err := s.cache.Workloads(namespace, key)
		if err != nil {
			return Result{}, wrap(err)
		}
		if len(workloads) == 0 {
			return Result{}, &Error{Code: CodeNoWorkloads}
		}

		// Background propagation: the API server removes the workload at
		// once and the garbage collector deletes its ReplicaSets, Jobs and
		// pods afterwards.
		bg := metav1.DeletePropagationBackground
		opts := metav1.DeleteOptions{PropagationPolicy: &bg}
		res := Result{At: at, Changed: []string{}}
		for _, w := range workloads {
			if err := s.delete(ctx, w, opts); err != nil && !apierrors.IsNotFound(err) {
				return res, withChanged(wrap(err), res.Changed)
			}
			res.Changed = append(res.Changed, ref(w))
		}
		return res, nil
	}()

	s.record(entry, res, err)
	return res, err
}

func (s *Service) patch(ctx context.Context, w party.Workload, patch []byte) error {
	apps := s.client.AppsV1()
	opts := metav1.PatchOptions{FieldManager: fieldManager}
	var err error
	switch w.Kind {
	case party.KindDeployment:
		_, err = apps.Deployments(w.Namespace).Patch(ctx, w.Name, types.StrategicMergePatchType, patch, opts)
	case party.KindStatefulSet:
		_, err = apps.StatefulSets(w.Namespace).Patch(ctx, w.Name, types.StrategicMergePatchType, patch, opts)
	case party.KindDaemonSet:
		_, err = apps.DaemonSets(w.Namespace).Patch(ctx, w.Name, types.StrategicMergePatchType, patch, opts)
	default:
		err = fmt.Errorf("cannot restart %s", w.Kind)
	}
	return err
}

func (s *Service) delete(ctx context.Context, w party.Workload, opts metav1.DeleteOptions) error {
	switch w.Kind {
	case party.KindDeployment:
		return s.client.AppsV1().Deployments(w.Namespace).Delete(ctx, w.Name, opts)
	case party.KindStatefulSet:
		return s.client.AppsV1().StatefulSets(w.Namespace).Delete(ctx, w.Name, opts)
	case party.KindDaemonSet:
		return s.client.AppsV1().DaemonSets(w.Namespace).Delete(ctx, w.Name, opts)
	case party.KindCronJob:
		return s.client.BatchV1().CronJobs(w.Namespace).Delete(ctx, w.Name, opts)
	default:
		return fmt.Errorf("cannot delete %s", w.Kind)
	}
}

// restartPatch builds the strategic merge patch kubectl sends:
// {"spec":{"template":{"metadata":{"annotations":{"…/restartedAt":"<RFC 3339>"}}}}}
func restartPatch(at time.Time) ([]byte, error) {
	return json.Marshal(map[string]any{
		"spec": map[string]any{
			"template": map[string]any{
				"metadata": map[string]any{
					"annotations": map[string]string{AnnotationRestartedAt: at.Format(time.RFC3339)},
				},
			},
		},
	})
}

func ref(w party.Workload) string {
	return party.WorkloadRef{Kind: w.Kind, Name: w.Name}.String()
}

// wrap turns an API or cache error into an *Error with a code.
func wrap(err error) error {
	var ae *Error
	if errors.As(err, &ae) {
		return err
	}
	return &Error{Code: CodeOf(err), Err: err}
}

func withChanged(err error, changed []string) error {
	var ae *Error
	if errors.As(err, &ae) {
		ae.Changed = changed
	}
	return err
}

// CodeOf maps any error to an error code.
func CodeOf(err error) string {
	var ae *Error
	switch {
	case err == nil:
		return ""
	case errors.As(err, &ae):
		return ae.Code
	case errors.Is(err, ErrNotReady):
		return CodeNotReady
	case apierrors.IsNotFound(err):
		return CodeNotFound
	case apierrors.IsForbidden(err):
		return CodeForbidden
	case apierrors.IsConflict(err):
		return CodeConflict
	default:
		return CodeUnavailable
	}
}

func (s *Service) record(e audit.Entry, res Result, err error) {
	e.OK = err == nil
	e.Error = CodeOf(err)
	e.Changed = res.Changed
	var ae *Error
	if errors.As(err, &ae) && len(ae.Changed) > 0 {
		e.Changed = ae.Changed
	}
	s.audit.Record(e)
}
