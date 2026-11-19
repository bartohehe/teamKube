package actions

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/bartohehe/teamkube/internal/audit"
	"github.com/bartohehe/teamkube/internal/party"
)

var now = time.Date(2026, 11, 17, 21, 40, 0, 0, time.UTC)

// stubCache serves pods and workloads from plain slices, like the informer
// cache would.
type stubCache struct {
	pods      []*corev1.Pod
	workloads []party.Workload
	certs     []*unstructured.Unstructured
	err       error
}

func (c *stubCache) Pod(namespace, name string) (*corev1.Pod, error) {
	if c.err != nil {
		return nil, c.err
	}
	for _, p := range c.pods {
		if p.Namespace == namespace && p.Name == name {
			return p, nil
		}
	}
	return nil, apierrors.NewNotFound(schema.GroupResource{Resource: "pods"}, name)
}

func (c *stubCache) Workloads(namespace, key string) ([]party.Workload, error) {
	if c.err != nil {
		return nil, c.err
	}
	return party.WorkloadsOf(c.workloads, namespace, key), nil
}

var ctrl = true

var (
	labels = map[string]string{party.LabelPartOf: "logiq"}

	ownedPod = &corev1.Pod{ObjectMeta: metav1.ObjectMeta{
		Namespace: "logiq", Name: "logiq-api-7f9c6d-x2kq8", UID: "uid-api", Labels: labels,
		OwnerReferences: []metav1.OwnerReference{{Kind: "ReplicaSet", Name: "logiq-api-7f9c6d", Controller: &ctrl}},
	}}
	orphanPod = &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Namespace: "logiq", Name: "debug", UID: "uid-debug", Labels: labels}}

	deploy = &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Namespace: "logiq", Name: "logiq-api", Labels: labels}}
	sts    = &appsv1.StatefulSet{ObjectMeta: metav1.ObjectMeta{Namespace: "logiq", Name: "logiq-db", Labels: labels}}
	ds     = &appsv1.DaemonSet{ObjectMeta: metav1.ObjectMeta{Namespace: "logiq", Name: "logiq-agent", Labels: labels}}
	cron   = &batchv1.CronJob{ObjectMeta: metav1.ObjectMeta{Namespace: "logiq", Name: "logiq-backup", Labels: labels}}
	pvc    = &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Namespace: "logiq", Name: "data-logiq-db-0"}}
)

func workloadsOf(objs ...metav1.Object) []party.Workload {
	var out []party.Workload
	for _, o := range objs {
		var kind party.WorkloadKind
		switch o.(type) {
		case *appsv1.Deployment:
			kind = party.KindDeployment
		case *appsv1.StatefulSet:
			kind = party.KindStatefulSet
		case *appsv1.DaemonSet:
			kind = party.KindDaemonSet
		case *batchv1.CronJob:
			kind = party.KindCronJob
		}
		out = append(out, party.Workload{Kind: kind, Namespace: o.GetNamespace(), Name: o.GetName(), Labels: o.GetLabels()})
	}
	return out
}

func newService(objs ...runtime.Object) (*Service, *fake.Clientset, *audit.Log) {
	client := fake.NewClientset(objs...)
	cache := &stubCache{pods: []*corev1.Pod{ownedPod, orphanPod}, workloads: workloadsOf(deploy, sts, ds, cron)}
	log := audit.New(slog.New(slog.NewTextHandler(io.Discard, nil)))
	return New(client, nil, cache, log, func() time.Time { return now }), client, log
}

func TestRevive(t *testing.T) {
	tests := []struct {
		name        string
		pod         string
		allowOrphan bool
		wantCode    string
		wantDeleted bool
	}{
		{name: "owned pod", pod: ownedPod.Name, wantDeleted: true},
		{name: "orphan needs confirmation", pod: orphanPod.Name, wantCode: CodeOrphan},
		{name: "orphan confirmed", pod: orphanPod.Name, allowOrphan: true, wantDeleted: true},
		{name: "unknown pod", pod: "ghost", wantCode: CodeNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, client, log := newService(ownedPod.DeepCopy(), orphanPod.DeepCopy())

			res, err := s.Revive(t.Context(), "10.0.0.5", "logiq", tt.pod, tt.allowOrphan)
			if got := CodeOf(err); got != tt.wantCode {
				t.Fatalf("code = %q, want %q (err %v)", got, tt.wantCode, err)
			}
			_, getErr := client.CoreV1().Pods("logiq").Get(context.Background(), tt.pod, metav1.GetOptions{})
			if deleted := apierrors.IsNotFound(getErr); deleted != tt.wantDeleted && tt.pod != "ghost" {
				t.Errorf("deleted = %v, want %v", deleted, tt.wantDeleted)
			}
			if tt.wantDeleted && (!res.At.Equal(now) || !reflect.DeepEqual(res.Changed, []string{"pod/" + tt.pod})) {
				t.Errorf("result = %+v", res)
			}

			entries := log.Entries()
			if len(entries) != 1 {
				t.Fatalf("audit entries = %d, want 1", len(entries))
			}
			e := entries[0]
			if e.Action != audit.ActionRevive || e.Target != tt.pod || e.Actor != "10.0.0.5" || e.OK != (tt.wantCode == "") || e.Error != tt.wantCode {
				t.Errorf("audit = %+v", e)
			}
		})
	}
}

func TestReviveSendsUIDPrecondition(t *testing.T) {
	s, client, _ := newService(ownedPod.DeepCopy())
	var got *metav1.Preconditions
	client.PrependReactor("delete", "pods", func(a k8stesting.Action) (bool, runtime.Object, error) {
		got = a.(k8stesting.DeleteActionImpl).DeleteOptions.Preconditions
		return false, nil, nil
	})
	if _, err := s.Revive(t.Context(), "me", "logiq", ownedPod.Name, false); err != nil {
		t.Fatal(err)
	}
	if got == nil || got.UID == nil || *got.UID != "uid-api" {
		t.Errorf("preconditions = %+v, want UID uid-api", got)
	}
}

func TestReviveForbidden(t *testing.T) {
	s, client, _ := newService(ownedPod.DeepCopy())
	client.PrependReactor("delete", "pods", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: "pods"}, ownedPod.Name, errors.New("rbac"))
	})
	_, err := s.Revive(t.Context(), "me", "logiq", ownedPod.Name, false)
	if CodeOf(err) != CodeForbidden {
		t.Errorf("code = %q, want forbidden", CodeOf(err))
	}
}

func TestRestart(t *testing.T) {
	s, client, log := newService(deploy.DeepCopy(), sts.DeepCopy(), ds.DeepCopy(), cron.DeepCopy())

	res, err := s.Restart(t.Context(), "me", "logiq", "logiq")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"deployment/logiq-api", "statefulset/logiq-db", "daemonset/logiq-agent"}
	if !reflect.DeepEqual(res.Changed, want) {
		t.Errorf("Changed = %v, want %v (CronJobs are not restarted)", res.Changed, want)
	}

	stamp := now.Format(time.RFC3339)
	ctx := context.Background()
	d, _ := client.AppsV1().Deployments("logiq").Get(ctx, "logiq-api", metav1.GetOptions{})
	st, _ := client.AppsV1().StatefulSets("logiq").Get(ctx, "logiq-db", metav1.GetOptions{})
	da, _ := client.AppsV1().DaemonSets("logiq").Get(ctx, "logiq-agent", metav1.GetOptions{})
	for name, ann := range map[string]map[string]string{
		"deployment":  d.Spec.Template.Annotations,
		"statefulset": st.Spec.Template.Annotations,
		"daemonset":   da.Spec.Template.Annotations,
	} {
		if ann[AnnotationRestartedAt] != stamp {
			t.Errorf("%s restartedAt = %q, want %q", name, ann[AnnotationRestartedAt], stamp)
		}
	}
	if e := log.Entries()[0]; e.Action != audit.ActionRestart || e.App != "logiq/logiq" || !e.OK || len(e.Changed) != 3 {
		t.Errorf("audit = %+v", e)
	}
}

func TestRestartErrors(t *testing.T) {
	t.Run("nothing to restart", func(t *testing.T) {
		s, _, _ := newService()
		_, err := s.Restart(t.Context(), "me", "logiq", "nope")
		if CodeOf(err) != CodeNoWorkloads {
			t.Errorf("code = %q", CodeOf(err))
		}
	})

	t.Run("stops at the first failure and reports what changed", func(t *testing.T) {
		s, client, log := newService(deploy.DeepCopy(), sts.DeepCopy(), ds.DeepCopy())
		client.PrependReactor("patch", "statefulsets", func(k8stesting.Action) (bool, runtime.Object, error) {
			return true, nil, apierrors.NewForbidden(schema.GroupResource{Group: "apps", Resource: "statefulsets"}, "logiq-db", errors.New("rbac"))
		})
		_, err := s.Restart(t.Context(), "me", "logiq", "logiq")
		var ae *Error
		if !errors.As(err, &ae) || ae.Code != CodeForbidden || !reflect.DeepEqual(ae.Changed, []string{"deployment/logiq-api"}) {
			t.Errorf("err = %#v", err)
		}
		if e := log.Entries()[0]; e.OK || e.Error != CodeForbidden || len(e.Changed) != 1 {
			t.Errorf("audit = %+v", e)
		}
	})

	t.Run("cluster not connected", func(t *testing.T) {
		s, _, _ := newService()
		s.cache = &stubCache{err: ErrNotReady}
		_, err := s.Restart(t.Context(), "me", "logiq", "logiq")
		if CodeOf(err) != CodeNotReady {
			t.Errorf("code = %q", CodeOf(err))
		}
	})
}

func TestDismiss(t *testing.T) {
	tests := []struct {
		name        string
		confirm     string
		wantCode    string
		wantDeleted bool
	}{
		{name: "wrong namespace typed", confirm: "logiq-prod", wantCode: CodeConfirm},
		{name: "empty confirmation", confirm: "", wantCode: CodeConfirm},
		{name: "confirmed, spaces trimmed", confirm: " logiq ", wantDeleted: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, client, log := newService(deploy.DeepCopy(), sts.DeepCopy(), ds.DeepCopy(), cron.DeepCopy(), pvc.DeepCopy())

			res, err := s.Dismiss(t.Context(), "me", "logiq", "logiq", tt.confirm)
			if got := CodeOf(err); got != tt.wantCode {
				t.Fatalf("code = %q, want %q", got, tt.wantCode)
			}

			ctx := context.Background()
			deps, _ := client.AppsV1().Deployments("logiq").List(ctx, metav1.ListOptions{})
			stss, _ := client.AppsV1().StatefulSets("logiq").List(ctx, metav1.ListOptions{})
			dss, _ := client.AppsV1().DaemonSets("logiq").List(ctx, metav1.ListOptions{})
			cjs, _ := client.BatchV1().CronJobs("logiq").List(ctx, metav1.ListOptions{})
			left := len(deps.Items) + len(stss.Items) + len(dss.Items) + len(cjs.Items)
			if tt.wantDeleted && left != 0 {
				t.Errorf("%d workloads left", left)
			}
			if !tt.wantDeleted && left != 4 {
				t.Errorf("workloads deleted without confirmation: %d left", left)
			}

			// Data stays.
			if _, err := client.CoreV1().PersistentVolumeClaims("logiq").Get(ctx, pvc.Name, metav1.GetOptions{}); err != nil {
				t.Errorf("PVC: %v", err)
			}
			if tt.wantDeleted {
				want := []string{"deployment/logiq-api", "statefulset/logiq-db", "daemonset/logiq-agent", "cronjob/logiq-backup"}
				if !reflect.DeepEqual(res.Changed, want) {
					t.Errorf("Changed = %v, want %v", res.Changed, want)
				}
			}
			if e := log.Entries()[0]; e.Action != audit.ActionDismiss || e.OK != tt.wantDeleted {
				t.Errorf("audit = %+v", e)
			}
		})
	}
}

func TestDismissUsesBackgroundPropagation(t *testing.T) {
	s, client, _ := newService(deploy.DeepCopy())
	var policy *metav1.DeletionPropagation
	client.PrependReactor("delete", "deployments", func(a k8stesting.Action) (bool, runtime.Object, error) {
		policy = a.(k8stesting.DeleteActionImpl).DeleteOptions.PropagationPolicy
		return false, nil, nil
	})
	s.cache = &stubCache{workloads: workloadsOf(deploy)}
	if _, err := s.Dismiss(t.Context(), "me", "logiq", "logiq", "logiq"); err != nil {
		t.Fatal(err)
	}
	if policy == nil || *policy != metav1.DeletePropagationBackground {
		t.Errorf("propagation = %v, want Background", policy)
	}
}

func TestCodeOf(t *testing.T) {
	gr := schema.GroupResource{Resource: "pods"}
	tests := []struct {
		err  error
		want string
	}{
		{nil, ""},
		{&Error{Code: CodeOrphan}, CodeOrphan},
		{ErrNotReady, CodeNotReady},
		{apierrors.NewNotFound(gr, "x"), CodeNotFound},
		{apierrors.NewForbidden(gr, "x", errors.New("no")), CodeForbidden},
		{apierrors.NewConflict(gr, "x", errors.New("uid")), CodeConflict},
		{errors.New("boom"), CodeUnavailable},
	}
	for _, tt := range tests {
		if got := CodeOf(tt.err); got != tt.want {
			t.Errorf("CodeOf(%v) = %q, want %q", tt.err, got, tt.want)
		}
	}
}

func (c *stubCache) Certificate(namespace, name string) (*unstructured.Unstructured, error) {
	if c.err != nil {
		return nil, c.err
	}
	for _, cert := range c.certs {
		if cert.GetNamespace() == namespace && cert.GetName() == name {
			return cert, nil
		}
	}
	return nil, apierrors.NewNotFound(certificatesGVR.GroupResource(), name)
}
