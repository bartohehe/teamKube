package cluster

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	fakediscovery "k8s.io/client-go/discovery/fake"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/bartohehe/teamkube/internal/party"
)

var discard = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestDiscover(t *testing.T) {
	gateway := &metav1.APIResourceList{
		GroupVersion: gatewayGroupVersion,
		APIResources: []metav1.APIResource{{Name: "httproutes"}, {Name: "gateways"}},
	}
	certs := &metav1.APIResourceList{GroupVersion: certManagerGroupVersion, APIResources: []metav1.APIResource{{Name: "certificates"}}}
	routesOnly := &metav1.APIResourceList{GroupVersion: gatewayGroupVersion, APIResources: []metav1.APIResource{{Name: "httproutes"}}}

	tests := []struct {
		name      string
		resources []*metav1.APIResourceList
		want      party.Capabilities
	}{
		{name: "bare Talos cluster", want: party.Capabilities{}},
		{name: "gateway and cert-manager", resources: []*metav1.APIResourceList{gateway, certs}, want: party.Capabilities{GatewayAPI: true, CertManager: true}},
		{name: "incomplete gateway API", resources: []*metav1.APIResourceList{routesOnly}, want: party.Capabilities{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := fake.NewClientset()
			client.Discovery().(*fakediscovery.FakeDiscovery).Resources = tt.resources
			got, err := Discover(client.Discovery())
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("Discover() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// TestClusterInput runs the informers against the client-go fake clientset
// and checks that the caches feed party.Build correctly, end to end.
func TestClusterInput(t *testing.T) {
	ctrl := true
	labels := map[string]string{party.LabelPartOf: "mymind", "app": "web"}

	objects := []runtime.Object{
		&corev1.Node{
			ObjectMeta: metav1.ObjectMeta{Name: "m920q"},
			Status:     corev1.NodeStatus{Conditions: []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue}}},
		},
		&appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Namespace: "mymind", Name: "mymind-web", UID: "uid-web", Labels: labels},
			Spec: appsv1.DeploymentSpec{Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "web", Image: "ghcr.io/me/mymind:2.3.0"}}},
			}},
		},
		&appsv1.ReplicaSet{ObjectMeta: metav1.ObjectMeta{
			Namespace: "mymind", Name: "mymind-web-6d8f9b",
			OwnerReferences: []metav1.OwnerReference{{Kind: "Deployment", Name: "mymind-web", UID: "uid-web", Controller: &ctrl}},
		}},
		&corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Namespace: "mymind", Name: "mymind-web-6d8f9b-2lq7k", Labels: labels},
			Status: corev1.PodStatus{
				Phase:      corev1.PodRunning,
				Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}},
			},
		},
		&corev1.Service{
			ObjectMeta: metav1.ObjectMeta{Namespace: "mymind", Name: "web"},
			Spec:       corev1.ServiceSpec{Selector: map[string]string{"app": "web"}},
		},
		&networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{Namespace: "mymind", Name: "web"},
			Spec: networkingv1.IngressSpec{
				TLS: []networkingv1.IngressTLS{{Hosts: []string{"mymind.home.arpa"}}},
				Rules: []networkingv1.IngressRule{{
					Host: "mymind.home.arpa",
					IngressRuleValue: networkingv1.IngressRuleValue{HTTP: &networkingv1.HTTPIngressRuleValue{
						Paths: []networkingv1.HTTPIngressPath{{Backend: networkingv1.IngressBackend{
							Service: &networkingv1.IngressServiceBackend{Name: "web"},
						}}},
					}},
				}},
			},
		},
	}

	client := fake.NewClientset(objects...)
	c, err := New(Options{Log: discard, Client: client})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	c.Start(ctx)
	waitSynced(ctx, t, c)

	in, err := c.Input(time.Now(), 3*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	snap := party.Build(in)

	if len(snap.Apps) != 1 {
		t.Fatalf("apps = %+v, want one", snap.Apps)
	}
	app := snap.Apps[0]
	if app.ID != "mymind/mymind" || app.Level != "2.3.0" || app.HP != (party.HP{Ready: 1, Total: 1}) {
		t.Errorf("app = %+v", app)
	}
	if app.PromotedAt == nil {
		t.Error("PromotedAt is nil, want the ReplicaSet creation time")
	}
	if len(app.Addresses) != 1 || app.Addresses[0].URL != "https://mymind.home.arpa" {
		t.Errorf("Addresses = %+v", app.Addresses)
	}
	if snap.Journey.Nodes != 1 || snap.Journey.Pods != 1 {
		t.Errorf("Journey = %+v", snap.Journey)
	}

	t.Run("a new pod triggers a change", func(t *testing.T) {
		drain(c.Changes())
		_, err := client.CoreV1().Pods("mymind").Create(ctx, &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Namespace: "mymind", Name: "extra", Labels: labels},
		}, metav1.CreateOptions{})
		if err != nil {
			t.Fatal(err)
		}
		select {
		case <-c.Changes():
		case <-ctx.Done():
			t.Fatal("no change signal after creating a pod")
		}
	})
}

func TestHTTPRoutes(t *testing.T) {
	route := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "gateway.networking.k8s.io/v1",
		"kind":       "HTTPRoute",
		"metadata":   map[string]any{"namespace": "logiq", "name": "logiq", "labels": map[string]any{party.LabelPartOf: "logiq"}},
		"spec": map[string]any{
			"hostnames":  []any{"logiq.home.arpa"},
			"parentRefs": []any{map[string]any{"name": "main", "namespace": "gateway", "sectionName": "https"}},
			"rules": []any{map[string]any{"backendRefs": []any{
				map[string]any{"name": "logiq-web", "port": int64(80)},
				map[string]any{"name": "elsewhere", "namespace": "other"},
			}}},
		},
	}}
	plainRoute := route.DeepCopy()
	plainRoute.SetName("plain")
	_ = unstructured.SetNestedSlice(plainRoute.Object, []any{map[string]any{"name": "main", "namespace": "gateway", "sectionName": "http"}}, "spec", "parentRefs")

	gateway := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "gateway.networking.k8s.io/v1",
		"kind":       "Gateway",
		"metadata":   map[string]any{"namespace": "gateway", "name": "main"},
		"spec": map[string]any{"listeners": []any{
			map[string]any{"name": "http", "protocol": "HTTP", "port": int64(80)},
			map[string]any{"name": "https", "protocol": "HTTPS", "port": int64(443)},
		}},
	}}

	got := httpRoutes([]runtime.Object{route, plainRoute}, []runtime.Object{gateway}, discard)
	if len(got) != 2 {
		t.Fatalf("routes = %+v", got)
	}
	if h := got[0].Hosts; len(h) != 1 || h[0] != (party.RouteHost{Host: "logiq.home.arpa", Secure: true}) {
		t.Errorf("https route hosts = %+v", h)
	}
	if s := got[0].Services; len(s) != 1 || s[0] != "logiq-web" {
		t.Errorf("services = %v, want only the same-namespace Service", s)
	}
	if h := got[1].Hosts; len(h) != 1 || h[0].Secure {
		t.Errorf("http route hosts = %+v, want insecure", h)
	}
}

// TestGatewayInformers checks that HTTPRoutes reach the snapshot through
// the dynamic informers when the Gateway API is present.
func TestGatewayInformers(t *testing.T) {
	route := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "gateway.networking.k8s.io/v1",
		"kind":       "HTTPRoute",
		"metadata":   map[string]any{"namespace": "adguard", "name": "adguard"},
		"spec":       map[string]any{"hostnames": []any{"adguard.home.arpa"}},
	}}
	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(), map[schema.GroupVersionResource]string{
		httpRoutesGVR: "HTTPRouteList",
		gatewaysGVR:   "GatewayList",
	}, route)
	client := fake.NewClientset(&corev1.Pod{ObjectMeta: metav1.ObjectMeta{Namespace: "adguard", Name: "adguard-home-0"}})

	c, err := New(Options{Log: discard, Client: client, Dynamic: dyn, Capabilities: party.Capabilities{GatewayAPI: true}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	c.Start(ctx)
	waitSynced(ctx, t, c)

	in, err := c.Input(time.Now(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	snap := party.Build(in)
	if len(snap.Apps) != 1 || len(snap.Apps[0].Addresses) != 1 || snap.Apps[0].Addresses[0].Host != "adguard.home.arpa" {
		t.Errorf("apps = %+v", snap.Apps)
	}
}

func waitSynced(ctx context.Context, t *testing.T, c *Cluster) {
	t.Helper()
	for !c.Synced() {
		select {
		case <-ctx.Done():
			t.Fatal("caches did not sync")
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func drain(ch <-chan struct{}) {
	for {
		select {
		case <-ch:
		default:
			return
		}
	}
}
