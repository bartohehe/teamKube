package party

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

var now = time.Date(2026, 11, 17, 22, 0, 0, 0, time.UTC)

func ago(d time.Duration) metav1.Time { return metav1.NewTime(now.Add(-d)) }

func pod(ns, name string, lbl map[string]string, phase corev1.PodPhase, ready bool, image string) *corev1.Pod {
	p := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name, Labels: lbl, CreationTimestamp: ago(48 * time.Hour)},
		Spec:       corev1.PodSpec{NodeName: "m920q", Containers: []corev1.Container{{Name: "app", Image: image}}},
		Status:     corev1.PodStatus{Phase: phase},
	}
	status := corev1.ConditionFalse
	if ready {
		status = corev1.ConditionTrue
	}
	p.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodReady, Status: status, LastTransitionTime: ago(time.Hour)}}
	p.Status.ContainerStatuses = []corev1.ContainerStatus{{Name: "app", Ready: ready}}
	return p
}

func workload(kind WorkloadKind, ns, name, uid string, lbl map[string]string, image string) Workload {
	return Workload{
		Kind: kind, Namespace: ns, Name: name, UID: types.UID(uid), Labels: lbl,
		Template: corev1.PodTemplateSpec{
			ObjectMeta: metav1.ObjectMeta{Labels: lbl},
			Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: image}}},
		},
	}
}

func TestBuild(t *testing.T) {
	logiqLabels := map[string]string{LabelPartOf: "logiq", "app": "api"}
	adguardLabels := map[string]string{LabelInstance: "adguard-home"}

	crashing := pod("logiq", "logiq-api-7f9c6d-x2kq8", logiqLabels, corev1.PodRunning, false, "ghcr.io/me/logiq-api:1.4.2")
	crashing.Status.ContainerStatuses[0].RestartCount = 7
	crashing.Status.ContainerStatuses[0].State.Waiting = &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}

	creating := pod("logiq", "logiq-api-7f9c6d-w5n3h", logiqLabels, corev1.PodPending, false, "ghcr.io/me/logiq-api:1.4.2")
	creating.Status.Conditions = nil
	creating.CreationTimestamp = ago(time.Minute)
	creating.Status.ContainerStatuses[0].State.Waiting = &corev1.ContainerStateWaiting{Reason: "ContainerCreating"}

	coredns := pod("kube-system", "coredns-5d78c9869d-4xk2p", nil, corev1.PodRunning, true, "coredns:1.12")
	backupDone := pod("backup", "backup-29123-abcde", nil, corev1.PodSucceeded, false, "restic:0.17")

	in := Input{
		Now:          now,
		TroubleAfter: 3 * time.Minute,
		Capabilities: Capabilities{GatewayAPI: true},
		Namespaces: []*corev1.Namespace{
			{ObjectMeta: metav1.ObjectMeta{Name: "courses", Annotations: map[string]string{AnnotationDisplayName: "Portal kursów", AnnotationColor: "#FFC25C"}}},
		},
		Nodes: []*corev1.Node{{
			ObjectMeta: metav1.ObjectMeta{Name: "m920q"},
			Status:     corev1.NodeStatus{Conditions: []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue, LastTransitionTime: ago(6 * 24 * time.Hour)}}},
		}},
		Pods: []*corev1.Pod{
			pod("mymind", "mymind-web-6d8f9b-2lq7k", map[string]string{"app": "web"}, corev1.PodRunning, true, "ghcr.io/me/mymind:2.3.0"),
			pod("mymind", "mymind-db-0", map[string]string{"app": "db"}, corev1.PodRunning, true, "postgres:16-alpine"),
			crashing, creating,
			pod("logiq", "logiq-web-55d8-9cmzv", map[string]string{LabelPartOf: "logiq", "app": "web"}, corev1.PodRunning, true, "ghcr.io/me/logiq-web:1.4.2"),
			pod("courses", "courses-portal-5f6d-r7wqa", nil, corev1.PodRunning, true, "ghcr.io/me/courses-portal:1.1.0"),
			pod("adguard", "adguard-home-0", adguardLabels, corev1.PodRunning, true, "adguard/adguardhome:v0.107.55"),
			coredns, backupDone,
		},
		Services: []*corev1.Service{
			{ObjectMeta: metav1.ObjectMeta{Namespace: "logiq", Name: "logiq-web"}, Spec: corev1.ServiceSpec{Selector: map[string]string{"app": "web"}}},
		},
		Workloads: []Workload{
			workload(KindDeployment, "mymind", "mymind-web", "mm-web", nil, "ghcr.io/me/mymind:2.3.0"),
			workload(KindStatefulSet, "mymind", "mymind-db", "mm-db", nil, "postgres:16-alpine"),
			workload(KindDeployment, "logiq", "logiq-web", "lq-web", map[string]string{LabelPartOf: "logiq"}, "ghcr.io/me/logiq-web:1.4.2"),
			workload(KindDeployment, "logiq", "logiq-api", "lq-api", map[string]string{LabelPartOf: "logiq"}, "ghcr.io/me/logiq-api:1.4.2"),
			workload(KindDeployment, "courses", "courses-portal", "pk", nil, "ghcr.io/me/courses-portal:1.1.0"),
			workload(KindStatefulSet, "adguard", "adguard-home", "ag", adguardLabels, "adguard/adguardhome:v0.107.55"),
			workload(KindCronJob, "backup", "backup", "bk", nil, "restic:0.17"),
			workload(KindDeployment, "kube-system", "coredns", "dns", nil, "coredns:1.12"),
		},
		Revisions: []Revision{
			{OwnerUID: "mm-web", CreatedAt: now.Add(-50 * time.Hour)},
			{OwnerUID: "mm-db", CreatedAt: now.Add(-12 * 24 * time.Hour)},
			{OwnerUID: "lq-api", CreatedAt: now.Add(-20 * time.Minute)},
		},
		Routes: []Route{
			// Resolved through the logiq-web Service selector, despite having no labels.
			{Namespace: "logiq", Services: []string{"logiq-web"}, Hosts: []RouteHost{{Host: "logiq.home.arpa", Secure: true}}},
			// No Service: grouped by namespace.
			{Namespace: "mymind", Services: []string{"missing"}, Hosts: []RouteHost{{Host: "mymind.home.arpa", Secure: true}, {Host: "*.mymind.home.arpa"}}},
			// Grouped by its own labels; plain HTTP.
			{Namespace: "adguard", Labels: adguardLabels, Hosts: []RouteHost{{Host: "adguard.home.arpa"}}},
			// Points at a namespace without a character.
			{Namespace: "ghost", Hosts: []RouteHost{{Host: "ghost.home.arpa"}}},
		},
	}

	snap := Build(in)

	t.Run("journey", func(t *testing.T) {
		since := now.Add(-6 * 24 * time.Hour)
		want := Journey{Since: &since, Nodes: 1, Apps: 5, Pods: 8, Trouble: 1}
		if !reflect.DeepEqual(snap.Journey, want) {
			t.Errorf("Journey = %+v, want %+v", snap.Journey, want)
		}
	})

	t.Run("apps sorted by name", func(t *testing.T) {
		var got []string
		for _, a := range snap.Apps {
			got = append(got, a.ID)
		}
		want := []string{"adguard/adguard-home", "backup/backup", "logiq/logiq", "mymind/mymind", "courses/courses"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("app IDs = %v, want %v", got, want)
		}
	})

	byID := map[string]App{}
	for _, a := range snap.Apps {
		byID[a.ID] = a
	}

	tests := []struct {
		id         string
		name       string
		initials   string
		colorIndex *int
		level      string
		hp         HP
		trouble    int
		effects    []Effect
		hosts      []Address
		promoted   *time.Time
	}{
		{
			id: "logiq/logiq", name: "logiq", initials: "LO", level: "1.4.2",
			hp: HP{Ready: 1, Total: 3}, trouble: 1,
			effects: []Effect{
				{EffectUnconscious, SeverityFailed, "CrashLoopBackOff"},
				{EffectRising, SeverityPending, "ContainerCreating"},
			},
			hosts:    []Address{{Host: "logiq.home.arpa", URL: "https://logiq.home.arpa"}},
			promoted: ptr(now.Add(-20 * time.Minute)),
		},
		{
			id: "mymind/mymind", name: "mymind", initials: "MY", level: "2.3.0",
			hp: HP{Ready: 2, Total: 2}, effects: []Effect{},
			hosts:    []Address{{Host: "mymind.home.arpa", URL: "https://mymind.home.arpa"}},
			promoted: ptr(now.Add(-50 * time.Hour)),
		},
		{
			id: "courses/courses", name: "Portal kursów", initials: "PK", colorIndex: ptr(3), level: "1.1.0",
			hp: HP{Ready: 1, Total: 1}, effects: []Effect{}, hosts: []Address{},
		},
		{
			id: "adguard/adguard-home", name: "adguard-home", initials: "AH", level: "v0.107.55",
			hp: HP{Ready: 1, Total: 1}, effects: []Effect{},
			hosts: []Address{{Host: "adguard.home.arpa", URL: "http://adguard.home.arpa"}},
		},
		{
			id: "backup/backup", name: "backup", initials: "BA", level: "0.17",
			hp: HP{Ready: 0, Total: 0}, effects: []Effect{{EffectResting, SeverityStopped, "Completed"}},
			hosts: []Address{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			a, ok := byID[tt.id]
			if !ok {
				t.Fatalf("app %q missing", tt.id)
			}
			if a.Name != tt.name || a.Initials != tt.initials || a.Level != tt.level {
				t.Errorf("name/initials/level = %q/%q/%q, want %q/%q/%q", a.Name, a.Initials, a.Level, tt.name, tt.initials, tt.level)
			}
			if !reflect.DeepEqual(a.ColorIndex, tt.colorIndex) {
				t.Errorf("ColorIndex = %v, want %v", a.ColorIndex, tt.colorIndex)
			}
			if a.HP != tt.hp || a.Trouble != tt.trouble {
				t.Errorf("HP/trouble = %+v/%d, want %+v/%d", a.HP, a.Trouble, tt.hp, tt.trouble)
			}
			if !reflect.DeepEqual(a.Effects, tt.effects) {
				t.Errorf("Effects = %+v, want %+v", a.Effects, tt.effects)
			}
			if !reflect.DeepEqual(a.Addresses, tt.hosts) {
				t.Errorf("Addresses = %+v, want %+v", a.Addresses, tt.hosts)
			}
			if !reflect.DeepEqual(a.PromotedAt, tt.promoted) {
				t.Errorf("PromotedAt = %v, want %v", a.PromotedAt, tt.promoted)
			}
		})
	}

	t.Run("system pods go to Zaplecze", func(t *testing.T) {
		if len(snap.System) != 1 || snap.System[0].Name != "coredns-5d78c9869d-4xk2p" {
			t.Errorf("System = %+v", snap.System)
		}
	})

	t.Run("crashing pod details", func(t *testing.T) {
		p := byID["logiq/logiq"].Pods[1] // sorted by name: -w5n3h, -x2kq8, web
		if p.Name != crashing.Name || p.Restarts != 7 || !p.Trouble || p.Node != "m920q" {
			t.Errorf("pod = %+v", p)
		}
	})

	t.Run("serializes empty lists as []", func(t *testing.T) {
		b, err := json.Marshal(Build(Input{Now: now}))
		if err != nil {
			t.Fatal(err)
		}
		want := `{"journey":{"since":null,"nodes":0,"apps":0,"pods":0,"trouble":0},"apps":[],"system":[],"capabilities":{"metrics":false,"gatewayApi":false,"certManager":false},"nodes":[],"places":[],"log":[]}`
		if string(b) != want {
			t.Errorf("JSON = %s\nwant   %s", b, want)
		}
	})
}

func TestBuildEquipmentAndResources(t *testing.T) {
	lbl := map[string]string{"app": "db"}
	sts := workload(KindStatefulSet, "mymind", "mymind-db", "db", lbl, "postgres:16-alpine")
	sts.ClaimTemplates = []string{"data"}
	sts.Template.Spec.Containers[0].EnvFrom = []corev1.EnvFromSource{{SecretRef: &corev1.SecretEnvSource{LocalObjectReference: corev1.LocalObjectReference{Name: "db-auth"}}}}
	sts.Template.Spec.Containers[0].Resources.Limits = corev1.ResourceList{
		corev1.ResourceCPU:    resource.MustParse("500m"),
		corev1.ResourceMemory: resource.MustParse("512Mi"),
	}

	p := pod("mymind", "mymind-db-0", lbl, corev1.PodRunning, true, "postgres:16-alpine")
	p.Spec = sts.Template.Spec
	p.Spec.Volumes = []corev1.Volume{{Name: "data", VolumeSource: corev1.VolumeSource{PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: "data-mymind-db-0"}}}}

	claim := func(name, size string) *corev1.PersistentVolumeClaim {
		return &corev1.PersistentVolumeClaim{
			ObjectMeta: metav1.ObjectMeta{Namespace: "mymind", Name: name},
			Status:     corev1.PersistentVolumeClaimStatus{Capacity: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(size)}},
		}
	}

	snap := Build(Input{
		Now:       now,
		Pods:      []*corev1.Pod{p},
		Workloads: []Workload{sts},
		Claims:    []*corev1.PersistentVolumeClaim{claim("data-mymind-db-0", "20Gi"), claim("data-mymind-db-1", "20Gi"), claim("unrelated", "1Gi")},
		Usage:     map[string]Usage{"mymind/mymind-db-0": {CPUMilli: 90, MemoryBytes: 226 << 20}},
	})
	if len(snap.Apps) != 1 {
		t.Fatalf("apps = %+v", snap.Apps)
	}
	a := snap.Apps[0]

	if want := []string{"postgres:16-alpine"}; !reflect.DeepEqual(a.Images, want) {
		t.Errorf("Images = %v, want %v", a.Images, want)
	}
	if a.Secrets != 1 {
		t.Errorf("Secrets = %d, want 1", a.Secrets)
	}
	wantVolumes := []Volume{{Name: "data-mymind-db-0", Bytes: 20 << 30}, {Name: "data-mymind-db-1", Bytes: 20 << 30}}
	if !reflect.DeepEqual(a.Volumes, wantVolumes) {
		t.Errorf("Volumes = %+v, want %+v", a.Volumes, wantVolumes)
	}
	if want := (&Resource{Usage: 90, Of: 500, Basis: BasisLimit}); !reflect.DeepEqual(a.CPU, want) {
		t.Errorf("CPU = %+v, want %+v", a.CPU, want)
	}
	if want := (&Resource{Usage: 226 << 20, Of: 512 << 20, Basis: BasisLimit}); !reflect.DeepEqual(a.Memory, want) {
		t.Errorf("Memory = %+v, want %+v", a.Memory, want)
	}
	if c := a.Pods[0].Containers; len(c) != 1 || c[0].Name != "app" {
		t.Errorf("Containers = %+v", c)
	}
}
