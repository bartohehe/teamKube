package party

import (
	"reflect"
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestSecretRefs(t *testing.T) {
	secretEnv := func(name string) corev1.EnvVar {
		return corev1.EnvVar{Name: "X", ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: name}, Key: "k",
		}}}
	}

	tests := []struct {
		name string
		spec corev1.PodSpec
		want []string
	}{
		{name: "none", spec: corev1.PodSpec{Containers: []corev1.Container{{Env: []corev1.EnvVar{{Name: "A", Value: "b"}}}}}, want: []string{}},
		{
			name: "envFrom, secretKeyRef and volume, deduplicated",
			spec: corev1.PodSpec{
				Containers: []corev1.Container{{
					EnvFrom: []corev1.EnvFromSource{{SecretRef: &corev1.SecretEnvSource{LocalObjectReference: corev1.LocalObjectReference{Name: "api-keys"}}}},
					Env:     []corev1.EnvVar{secretEnv("db"), secretEnv("api-keys")},
				}},
				Volumes: []corev1.Volume{{Name: "tls", VolumeSource: corev1.VolumeSource{Secret: &corev1.SecretVolumeSource{SecretName: "tls"}}}},
			},
			want: []string{"api-keys", "db", "tls"},
		},
		{
			name: "init containers and projected volumes",
			spec: corev1.PodSpec{
				InitContainers: []corev1.Container{{Env: []corev1.EnvVar{secretEnv("migrate")}}},
				Volumes: []corev1.Volume{{Name: "p", VolumeSource: corev1.VolumeSource{Projected: &corev1.ProjectedVolumeSource{
					Sources: []corev1.VolumeProjection{{Secret: &corev1.SecretProjection{LocalObjectReference: corev1.LocalObjectReference{Name: "proj"}}}},
				}}}},
			},
			want: []string{"migrate", "proj"},
		},
		{
			name: "configmaps do not count",
			spec: corev1.PodSpec{Containers: []corev1.Container{{EnvFrom: []corev1.EnvFromSource{{ConfigMapRef: &corev1.ConfigMapEnvSource{LocalObjectReference: corev1.LocalObjectReference{Name: "cfg"}}}}}}},
			want: []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SecretRefs(&tt.spec); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SecretRefs() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsStatefulClaim(t *testing.T) {
	tests := []struct {
		claim, template, sts string
		want                 bool
	}{
		{"data-mymind-db-0", "data", "mymind-db", true},
		{"data-mymind-db-12", "data", "mymind-db", true},
		{"data-mymind-db-", "data", "mymind-db", false},
		{"data-mymind-db-x", "data", "mymind-db", false},
		{"data-mymind-db-replica-0", "data", "mymind-db", false},
		{"other-mymind-db-0", "data", "mymind-db", false},
	}
	for _, tt := range tests {
		if got := IsStatefulClaim(tt.claim, tt.template, tt.sts); got != tt.want {
			t.Errorf("IsStatefulClaim(%q, %q, %q) = %v, want %v", tt.claim, tt.template, tt.sts, got, tt.want)
		}
	}
}

func TestClaimBytes(t *testing.T) {
	bound := &corev1.PersistentVolumeClaim{
		Spec:   corev1.PersistentVolumeClaimSpec{Resources: corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse("10Gi")}}},
		Status: corev1.PersistentVolumeClaimStatus{Capacity: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse("20Gi")}},
	}
	pending := &corev1.PersistentVolumeClaim{
		Spec: corev1.PersistentVolumeClaimSpec{Resources: corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse("1Gi")}}},
	}
	if got := ClaimBytes(bound); got != 20<<30 {
		t.Errorf("bound = %d, want capacity", got)
	}
	if got := ClaimBytes(pending); got != 1<<30 {
		t.Errorf("pending = %d, want request", got)
	}
	if got := ClaimBytes(&corev1.PersistentVolumeClaim{}); got != 0 {
		t.Errorf("empty = %d", got)
	}
}

func TestPodContainers(t *testing.T) {
	pod := &corev1.Pod{
		Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: "app"}, {Name: "proxy"}, {Name: "oom"}}},
		Status: corev1.PodStatus{ContainerStatuses: []corev1.ContainerStatus{
			{Name: "app", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}}},
			{Name: "proxy", LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{ExitCode: 0}}},
			{Name: "oom", LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{ExitCode: 137, Reason: "OOMKilled"}}},
		}},
	}
	want := []Container{{Name: "app", Crashed: true}, {Name: "proxy"}, {Name: "oom", Crashed: true}}
	if got := PodContainers(pod); !reflect.DeepEqual(got, want) {
		t.Errorf("PodContainers() = %+v, want %+v", got, want)
	}
}

func TestResourceStat(t *testing.T) {
	res := func(limit, request string) corev1.ResourceRequirements {
		r := corev1.ResourceRequirements{Limits: corev1.ResourceList{}, Requests: corev1.ResourceList{}}
		if limit != "" {
			r.Limits[corev1.ResourceCPU] = resource.MustParse(limit)
		}
		if request != "" {
			r.Requests[corev1.ResourceCPU] = resource.MustParse(request)
		}
		return r
	}
	running := func(name string, containers ...corev1.ResourceRequirements) *corev1.Pod {
		p := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Namespace: "ns", Name: name}, Status: corev1.PodStatus{Phase: corev1.PodRunning}}
		for _, r := range containers {
			p.Spec.Containers = append(p.Spec.Containers, corev1.Container{Resources: r})
		}
		return p
	}
	usage := map[string]Usage{"ns/a": {CPUMilli: 60}, "ns/b": {CPUMilli: 30}}

	pending := running("b", res("1", ""))
	pending.Status.Phase = corev1.PodPending

	tests := []struct {
		name  string
		pods  []*corev1.Pod
		usage map[string]Usage
		want  *Resource
	}{
		{name: "no metrics API", pods: []*corev1.Pod{running("a", res("500m", ""))}, usage: nil, want: nil},
		{name: "no samples", pods: []*corev1.Pod{running("zzz", res("500m", ""))}, usage: usage, want: nil},
		{name: "limits", pods: []*corev1.Pod{running("a", res("500m", "100m")), running("b", res("500m", ""))}, usage: usage, want: &Resource{Usage: 90, Of: 1000, Basis: BasisLimit}},
		{name: "requests when a limit is missing", pods: []*corev1.Pod{running("a", res("500m", "100m"), res("", "50m"))}, usage: usage, want: &Resource{Usage: 60, Of: 150, Basis: BasisRequest}},
		{name: "usage alone", pods: []*corev1.Pod{running("a", res("", ""))}, usage: usage, want: &Resource{Usage: 60}},
		{name: "pending pods are skipped", pods: []*corev1.Pod{running("a", res("250m", "")), pending}, usage: usage, want: &Resource{Usage: 60, Of: 250, Basis: BasisLimit}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResourceStat(tt.pods, tt.usage, corev1.ResourceCPU)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ResourceStat() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
