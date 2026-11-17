package cluster

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	metricsv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"

	"github.com/bartohehe/teamkube/internal/party"
)

func webPod() *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Namespace: "mymind", Name: "web-0", Labels: map[string]string{party.LabelPartOf: "mymind"}},
		Spec: corev1.PodSpec{Containers: []corev1.Container{
			{Name: "app", Resources: corev1.ResourceRequirements{Limits: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("500m")}}},
			{Name: "sidecar", Resources: corev1.ResourceRequirements{Limits: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("100m")}}},
		}},
		Status: corev1.PodStatus{Phase: corev1.PodRunning},
	}
}

func startCluster(t *testing.T, opts Options) (*Cluster, context.Context) {
	t.Helper()
	opts.Log = discard
	c, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	c.Start(ctx)
	waitSynced(ctx, t, c)
	return c, ctx
}

func TestPodMetricsReachTheSnapshot(t *testing.T) {
	metrics := func(context.Context) (*metricsv1beta1.PodMetricsList, error) {
		return &metricsv1beta1.PodMetricsList{Items: []metricsv1beta1.PodMetrics{{
			ObjectMeta: metav1.ObjectMeta{Namespace: "mymind", Name: "web-0"},
			Containers: []metricsv1beta1.ContainerMetrics{
				{Name: "app", Usage: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("80m"), corev1.ResourceMemory: resource.MustParse("200Mi")}},
				{Name: "sidecar", Usage: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("10m"), corev1.ResourceMemory: resource.MustParse("26Mi")}},
			},
		}}}, nil
	}
	c, ctx := startCluster(t, Options{
		Client:       fake.NewClientset(webPod()),
		PodMetrics:   metrics,
		Capabilities: party.Capabilities{Metrics: true},
	})

	for {
		in, err := c.Input(time.Now(), time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		if len(in.Usage) > 0 {
			app := party.Build(in).Apps[0]
			if want := (party.Resource{Usage: 90, Of: 600, Basis: party.BasisLimit}); app.CPU == nil || *app.CPU != want {
				t.Errorf("CPU = %+v, want %+v", app.CPU, want)
			}
			if app.Memory == nil || app.Memory.Usage != 226<<20 || app.Memory.Of != 0 {
				t.Errorf("Memory = %+v, want 226 MiB with no limit", app.Memory)
			}
			return
		}
		select {
		case <-ctx.Done():
			t.Fatal("usage never arrived")
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func TestMetricsCapabilityNeedsAFunction(t *testing.T) {
	c, _ := startCluster(t, Options{Client: fake.NewClientset(), Capabilities: party.Capabilities{Metrics: true}})
	if c.Capabilities().Metrics {
		t.Error("Metrics capability kept without a PodMetrics function")
	}
}

func TestPodLogs(t *testing.T) {
	c, ctx := startCluster(t, Options{Client: fake.NewClientset(webPod())})

	tests := []struct {
		name      string
		pod       string
		container string
		wantErr   error
	}{
		{name: "main container by default", pod: "web-0"},
		{name: "named container", pod: "web-0", container: "sidecar"},
		{name: "unknown container", pod: "web-0", container: "nope", wantErr: ErrContainerNotFound},
		{name: "unknown pod", pod: "ghost", wantErr: ErrPodNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := c.PodLogs(ctx, "mymind", tt.pod, tt.container, false)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("PodLogs() error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			defer func() { _ = r.Close() }()
			// The fake clientset answers every log request with "fake logs".
			b, err := io.ReadAll(r)
			if err != nil || string(b) != "fake logs" {
				t.Errorf("log = %q, %v", b, err)
			}
		})
	}
}

func TestCacheLookups(t *testing.T) {
	deploy := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Namespace: "mymind", Name: "web", Labels: map[string]string{party.LabelPartOf: "mymind"}}}
	other := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Namespace: "mymind", Name: "tool", Labels: map[string]string{party.LabelPartOf: "tool"}}}
	c, _ := startCluster(t, Options{Client: fake.NewClientset(webPod(), deploy, other)})

	if p, err := c.Pod("mymind", "web-0"); err != nil || p.Name != "web-0" {
		t.Errorf("Pod() = %v, %v", p, err)
	}
	if _, err := c.Pod("mymind", "ghost"); err == nil {
		t.Error("Pod(ghost) found something")
	}
	ws, err := c.Workloads("mymind", "mymind")
	if err != nil || len(ws) != 1 || ws[0].Name != "web" {
		t.Errorf("Workloads() = %+v, %v", ws, err)
	}
}
