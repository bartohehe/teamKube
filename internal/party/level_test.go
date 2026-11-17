package party

import (
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
)

func TestImageLevel(t *testing.T) {
	const digest = "sha256:4f1c2e9ab37d0c51e2f8c6a1d9b4e7f00112233445566778899aabbccddeeff"

	tests := []struct {
		image string
		want  string
	}{
		{"ghcr.io/bartohehe/logiq-api:1.4.2", "1.4.2"},
		{"postgres:16-alpine", "16-alpine"},
		{"adguard/adguardhome:v0.107.55", "v0.107.55"},
		{"nginx", "latest"},
		{"nginx:latest", "latest"},
		{"registry.home.arpa:5000/app", "latest"},
		{"registry.home.arpa:5000/app:2.0", "2.0"},
		{"app@" + digest, "4f1c2e9"},
		{"app:latest@" + digest, "4f1c2e9"},
		{"app:3.1@" + digest, "3.1"},
		{"app@abc", "abc"},
	}
	for _, tt := range tests {
		t.Run(tt.image, func(t *testing.T) {
			if got := ImageLevel(tt.image); got != tt.want {
				t.Errorf("ImageLevel(%q) = %q, want %q", tt.image, got, tt.want)
			}
		})
	}
}

func TestMainWorkload(t *testing.T) {
	dep := func(name string) Workload { return Workload{Kind: KindDeployment, Name: name} }
	sts := func(name string) Workload { return Workload{Kind: KindStatefulSet, Name: name} }

	tests := []struct {
		name      string
		workloads []Workload
		key       string
		want      string
	}{
		{name: "empty", workloads: nil, key: "x", want: ""},
		{name: "named like the key", workloads: []Workload{dep("logiq-api"), dep("logiq")}, key: "logiq", want: "logiq"},
		{name: "first deployment alphabetically", workloads: []Workload{dep("logiq-web"), dep("logiq-api")}, key: "logiq", want: "logiq-api"},
		{name: "deployment before statefulset", workloads: []Workload{sts("a-db"), dep("z-web")}, key: "app", want: "z-web"},
		{name: "statefulset key match beats deployment", workloads: []Workload{dep("adguard-ui"), sts("adguard")}, key: "adguard", want: "adguard"},
		{name: "only a statefulset", workloads: []Workload{sts("mymind-db")}, key: "mymind", want: "mymind-db"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MainWorkload(tt.workloads, tt.key)
			name := ""
			if got != nil {
				name = got.Name
			}
			if name != tt.want {
				t.Errorf("MainWorkload() = %q, want %q", name, tt.want)
			}
		})
	}
}

func TestMainContainer(t *testing.T) {
	spec := &corev1.PodSpec{Containers: []corev1.Container{{Name: "proxy"}, {Name: "app"}}}

	tests := []struct {
		name        string
		annotations map[string]string
		spec        *corev1.PodSpec
		want        string
	}{
		{name: "first container", spec: spec, want: "proxy"},
		{name: "default-container annotation", annotations: map[string]string{annotationDefaultContainer: "app"}, spec: spec, want: "app"},
		{name: "annotation names a missing container", annotations: map[string]string{annotationDefaultContainer: "nope"}, spec: spec, want: "proxy"},
		{name: "no containers", spec: &corev1.PodSpec{}, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MainContainer(tt.annotations, tt.spec)
			name := ""
			if got != nil {
				name = got.Name
			}
			if name != tt.want {
				t.Errorf("MainContainer() = %q, want %q", name, tt.want)
			}
		})
	}
}

func TestLastPromotion(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 11, d, 12, 0, 0, 0, time.UTC) }
	revisions := []Revision{
		{OwnerUID: "web", CreatedAt: day(10)},
		{OwnerUID: "web", CreatedAt: day(15)},
		{OwnerUID: "db", CreatedAt: day(12)},
		{OwnerUID: "other-app", CreatedAt: day(17)},
	}

	tests := []struct {
		name   string
		owners map[types.UID]bool
		want   *time.Time
	}{
		{name: "newest of own revisions", owners: map[types.UID]bool{"web": true, "db": true}, want: ptr(day(15))},
		{name: "single owner", owners: map[types.UID]bool{"db": true}, want: ptr(day(12))},
		{name: "no revisions", owners: map[types.UID]bool{"cron": true}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := LastPromotion(tt.owners, revisions)
			if (got == nil) != (tt.want == nil) || (got != nil && !got.Equal(*tt.want)) {
				t.Errorf("LastPromotion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func ptr[T any](v T) *T { return &v }
