package cluster

import (
	"context"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	eventsv1 "k8s.io/api/events/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes/fake"
	metricsv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"

	"github.com/bartohehe/teamkube/internal/party"
)

func TestConvertEvents(t *testing.T) {
	t1 := time.Date(2026, 11, 19, 21, 0, 0, 0, time.UTC)
	t2 := t1.Add(5 * time.Minute)
	events := []*eventsv1.Event{
		{ // new API with a series
			EventTime: metav1.NewMicroTime(t1), Type: "Warning", Reason: "BackOff", Note: "Back-off",
			Series:    &eventsv1.EventSeries{Count: 7, LastObservedTime: metav1.NewMicroTime(t2)},
			Regarding: corev1.ObjectReference{Kind: "Pod", Namespace: "logiq", Name: "api-0"},
		},
		{ // written through core/v1: only deprecated fields
			ObjectMeta:              metav1.ObjectMeta{CreationTimestamp: metav1.NewTime(t1)},
			DeprecatedLastTimestamp: metav1.NewTime(t2), DeprecatedCount: 3,
			Type: "Normal", Reason: "NodeReady", Regarding: corev1.ObjectReference{Kind: "Node", Name: "m920q"},
		},
	}
	got := convertEvents(events)
	if got[0].At != t2 || got[0].Count != 7 || got[0].Kind != "Pod" || got[0].Name != "api-0" {
		t.Errorf("series event = %+v", got[0])
	}
	if !got[1].At.Equal(t2) || got[1].Count != 3 || got[1].Kind != "Node" {
		t.Errorf("legacy event = %+v", got[1])
	}
}

func TestParseDisk(t *testing.T) {
	d, ok := parseDisk([]byte(`{"node":{"nodeName":"m920q","fs":{"usedBytes":105226698752,"capacityBytes":255550554112}}}`))
	if !ok || d.UsedBytes != 105226698752 || d.CapacityBytes != 255550554112 {
		t.Errorf("parseDisk() = %+v, %v", d, ok)
	}
	if _, ok := parseDisk([]byte(`{"node":{"fs":{}}}`)); ok {
		t.Error("missing fields accepted")
	}
	if _, ok := parseDisk([]byte(`not json`)); ok {
		t.Error("garbage accepted")
	}
}

func certificate(ns, name, secret string, dns []string, status map[string]any) *unstructured.Unstructured {
	dnsAny := make([]any, len(dns))
	for i, d := range dns {
		dnsAny[i] = d
	}
	obj := map[string]any{
		"apiVersion": "cert-manager.io/v1",
		"kind":       "Certificate",
		"metadata":   map[string]any{"namespace": ns, "name": name},
		"spec":       map[string]any{"secretName": secret, "dnsNames": dnsAny},
	}
	if status != nil {
		obj["status"] = status
	}
	return &unstructured.Unstructured{Object: obj}
}

func TestCampAndMapThroughInformers(t *testing.T) {
	notAfter := time.Now().Add(6 * 24 * time.Hour).UTC().Truncate(time.Second)
	cert := certificate("mymind", "mymind-tls", "mymind-tls", []string{"mymind.home.arpa"}, map[string]any{
		"notAfter":   notAfter.Format(time.RFC3339),
		"conditions": []any{map[string]any{"type": "Ready", "status": "True", "reason": "Ready"}},
	})
	fresh := certificate("logiq", "logiq-tls", "logiq-tls", []string{"logiq.home.arpa"}, nil)
	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(), map[schema.GroupVersionResource]string{
		CertificatesGVR: "CertificateList",
	}, cert, fresh)

	node := &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: "m920q"},
		Status: corev1.NodeStatus{Allocatable: corev1.ResourceList{
			corev1.ResourceCPU: resource.MustParse("6"), corev1.ResourceMemory: resource.MustParse("16Gi"), corev1.ResourcePods: resource.MustParse("110"),
		}},
	}
	client := fake.NewClientset(node, webPod(), &eventsv1.Event{
		ObjectMeta: metav1.ObjectMeta{Namespace: "mymind", Name: "e1"},
		EventTime:  metav1.NewMicroTime(time.Now()), Type: "Warning", Reason: "BackOff", Note: "Back-off restarting failed container",
		Regarding: corev1.ObjectReference{Kind: "Pod", Namespace: "mymind", Name: "web-0"},
	})

	nodeMetrics := func(context.Context) (*metricsv1beta1.NodeMetricsList, error) {
		return &metricsv1beta1.NodeMetricsList{Items: []metricsv1beta1.NodeMetrics{{
			ObjectMeta: metav1.ObjectMeta{Name: "m920q"},
			Usage:      corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("1900m"), corev1.ResourceMemory: resource.MustParse("9Gi")},
		}}}, nil
	}
	podMetrics := func(context.Context) (*metricsv1beta1.PodMetricsList, error) {
		return &metricsv1beta1.PodMetricsList{}, nil
	}
	stats := func(context.Context, string) ([]byte, error) {
		return []byte(`{"node":{"fs":{"usedBytes":100,"capacityBytes":400}}}`), nil
	}

	c, ctx := startCluster(t, Options{
		Client: client, Dynamic: dyn, PodMetrics: podMetrics, NodeMetrics: nodeMetrics, NodeStats: stats,
		Capabilities: party.Capabilities{Metrics: true, CertManager: true},
	})

	// Metrics and disk arrive from their pollers shortly after start.
	var in party.Input
	for {
		var err error
		if in, err = c.Input(time.Now(), time.Minute); err != nil {
			t.Fatal(err)
		}
		if len(in.NodeUsage) > 0 && len(in.NodeDisk) > 0 {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("node usage %v, disk %v never arrived", in.NodeUsage, in.NodeDisk)
		case <-time.After(10 * time.Millisecond):
		}
	}

	if len(in.Certificates) != 2 || len(in.Events) != 1 {
		t.Fatalf("certificates %+v, events %+v", in.Certificates, in.Events)
	}
	snap := party.Build(in)
	n := snap.Nodes[0]
	if n.CPU == nil || n.CPU.Usage != 1900 || n.CPU.Of != 6000 || n.Disk == nil || n.Disk.Usage != 100 {
		t.Errorf("node = %+v", n)
	}
	if len(snap.Log) != 1 || snap.Log[0].Kind != party.LogCrashed || snap.Log[0].AppID != "mymind/mymind" {
		t.Errorf("log = %+v", snap.Log)
	}

	u, err := c.Certificate("mymind", "mymind-tls")
	if err != nil || u.GetName() != "mymind-tls" {
		t.Errorf("Certificate() = %v, %v", u, err)
	}
	var mine *party.Certificate
	for i := range in.Certificates {
		if in.Certificates[i].Name == "mymind-tls" {
			mine = &in.Certificates[i]
		}
	}
	if mine == nil || mine.NotAfter == nil || !mine.NotAfter.Equal(notAfter) || mine.Ready != "True" || mine.SecretName != "mymind-tls" {
		t.Errorf("certificate = %+v", mine)
	}
}

func TestCertificateWithoutCertManager(t *testing.T) {
	c, _ := startCluster(t, Options{Client: fake.NewClientset()})
	if _, err := c.Certificate("a", "b"); err == nil {
		t.Error("Certificate() without cert-manager returned no error")
	}
}
