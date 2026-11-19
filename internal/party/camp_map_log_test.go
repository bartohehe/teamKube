package party

import (
	"reflect"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/bartohehe/teamkube/internal/audit"
)

func TestNodeViews(t *testing.T) {
	node := &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: "m920q", Annotations: map[string]string{AnnotationModel: "ThinkCentre M920q"}},
		Status: corev1.NodeStatus{
			NodeInfo: corev1.NodeSystemInfo{OSImage: "Talos (v1.11.0)"},
			Allocatable: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("6"),
				corev1.ResourceMemory: resource.MustParse("16Gi"),
				corev1.ResourcePods:   resource.MustParse("110"),
			},
			Conditions: []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue, LastTransitionTime: ago(6 * 24 * time.Hour)}},
		},
	}
	fresh := &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: "a-new"},
		Status: corev1.NodeStatus{
			NodeInfo:   corev1.NodeSystemInfo{OSImage: "Talos (v1.11.0)"},
			Conditions: []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionFalse, LastTransitionTime: ago(time.Minute)}},
		},
	}
	onNode := func(name string, phase corev1.PodPhase) *corev1.Pod {
		return &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: corev1.PodSpec{NodeName: "m920q"}, Status: corev1.PodStatus{Phase: phase}}
	}

	got := NodeViews(
		[]*corev1.Node{node, fresh},
		[]*corev1.Pod{onNode("a", corev1.PodRunning), onNode("b", corev1.PodPending), onNode("done", corev1.PodSucceeded)},
		map[string]Usage{"m920q": {CPUMilli: 1900, MemoryBytes: 9 << 30}},
		map[string]Disk{"m920q": {UsedBytes: 98 << 30, CapacityBytes: 238 << 30}},
	)

	if len(got) != 2 || got[0].Name != "a-new" {
		t.Fatalf("nodes = %+v, want sorted by name", got)
	}
	n := got[1]
	if !n.Ready || n.Model != "ThinkCentre M920q" || n.Since == nil || !n.Since.Equal(now.Add(-6*24*time.Hour)) {
		t.Errorf("node = %+v", n)
	}
	if want := (&Resource{Usage: 1900, Of: 6000, Basis: BasisLimit}); !reflect.DeepEqual(n.CPU, want) {
		t.Errorf("CPU = %+v", n.CPU)
	}
	if n.Memory == nil || n.Memory.Of != 16<<30 || n.Disk == nil || n.Disk.Usage != 98<<30 {
		t.Errorf("memory/disk = %+v / %+v", n.Memory, n.Disk)
	}
	if n.Pods != (PodSlots{Used: 2, Capacity: 110}) {
		t.Errorf("pods = %+v (completed pods do not take a slot)", n.Pods)
	}

	other := got[0]
	if other.Ready || other.Model != "Talos (v1.11.0)" || other.CPU != nil || other.Disk != nil {
		t.Errorf("node without data = %+v", other)
	}
}

func TestCertState(t *testing.T) {
	in := func(d time.Duration) *time.Time { v := now.Add(d); return &v }
	day := 24 * time.Hour

	tests := []struct {
		name string
		cert Certificate
		want string
	}{
		{name: "valid", cert: Certificate{NotAfter: in(60 * day), Ready: "True"}, want: CertValid},
		{name: "expiring", cert: Certificate{NotAfter: in(6 * day), Ready: "True"}, want: CertExpiring},
		{name: "exactly 14 days", cert: Certificate{NotAfter: in(14 * day), Ready: "True"}, want: CertExpiring},
		{name: "expired", cert: Certificate{NotAfter: in(-time.Hour), Ready: "False", ReadyReason: "Expired"}, want: CertExpired},
		{name: "renewal failing", cert: Certificate{NotAfter: in(40 * day), Ready: "False", ReadyReason: "Failed"}, want: CertFailing},
		{name: "never issued, error", cert: Certificate{Ready: "False", ReadyReason: "Failed"}, want: CertFailing},
		{name: "being issued", cert: Certificate{Ready: "False", ReadyReason: "DoesNotExist"}, want: CertPending},
		{name: "no status yet", cert: Certificate{}, want: CertPending},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CertState(tt.cert, now); got != tt.want {
				t.Errorf("CertState() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMatchCertificate(t *testing.T) {
	certs := []Certificate{
		{Namespace: "logiq", Name: "by-secret", SecretName: "logiq-tls", DNSNames: []string{"other.home.arpa"}},
		{Namespace: "mymind", Name: "exact", DNSNames: []string{"mymind.home.arpa"}},
		{Namespace: "infra", Name: "wildcard", DNSNames: []string{"*.home.arpa"}},
	}
	tests := []struct {
		name string
		host placeHost
		want string
	}{
		{name: "Ingress TLS secret wins", host: placeHost{host: "logiq.home.arpa", namespace: "logiq", secretName: "logiq-tls"}, want: "by-secret"},
		{name: "secret in another namespace does not count", host: placeHost{host: "x.example", namespace: "other", secretName: "logiq-tls"}, want: ""},
		{name: "exact DNS name beats wildcard", host: placeHost{host: "mymind.home.arpa"}, want: "exact"},
		{name: "wildcard", host: placeHost{host: "kursy.home.arpa"}, want: "wildcard"},
		{name: "wildcard covers one label only", host: placeHost{host: "a.b.home.arpa"}, want: ""},
		{name: "wildcard does not cover the apex", host: placeHost{host: "home.arpa"}, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			if c := matchCertificate(tt.host, certs); c != nil {
				got = c.Name
			}
			if got != tt.want {
				t.Errorf("matchCertificate() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildPlaces(t *testing.T) {
	notAfter := now.Add(6 * 24 * time.Hour)
	apps := map[string]*App{"mymind/mymind": {ID: "mymind/mymind", Name: "MyMind", Initials: "MM"}}
	hosts := []placeHost{
		{host: "mymind.home.arpa", namespace: "mymind", secure: true, appID: "mymind/mymind"},
		{host: "mymind.home.arpa", namespace: "mymind", appID: "mymind/mymind"}, // same host on a second route
		{host: "ghost.home.arpa", namespace: "ghost"},
	}
	certs := []Certificate{{Namespace: "mymind", Name: "mymind-tls", DNSNames: []string{"mymind.home.arpa"}, NotAfter: &notAfter, Ready: "True"}}

	got := buildPlaces(hosts, apps, certs, true, now)
	if len(got) != 2 || got[0].Host != "ghost.home.arpa" || got[1].Host != "mymind.home.arpa" {
		t.Fatalf("places = %+v", got)
	}
	mm := got[1]
	if mm.URL != "https://mymind.home.arpa" || mm.AppName != "MyMind" || mm.Certificate == nil || mm.Certificate.State != CertExpiring {
		t.Errorf("place = %+v, cert %+v", mm, mm.Certificate)
	}
	if got[0].AppID != "" || got[0].URL != "http://ghost.home.arpa" || got[0].Certificate != nil {
		t.Errorf("place without app = %+v", got[0])
	}

	// Without cert-manager the column disappears: no certificates at all.
	if p := buildPlaces(hosts, apps, certs, false, now); p[1].Certificate != nil {
		t.Error("certificate shown without cert-manager")
	}
}

func TestTranslateEvent(t *testing.T) {
	ev := func(kind, typ, reason, note string) Event {
		return Event{At: now, Type: typ, Reason: reason, Note: note, Kind: kind, Namespace: "logiq", Name: "x"}
	}
	tests := []struct {
		name     string
		event    Event
		wantKind LogKind
		wantSev  Severity
		wantSkip bool
	}{
		{name: "crash loop", event: ev("Pod", "Warning", "BackOff", "Back-off restarting failed container api in pod x"), wantKind: LogCrashed, wantSev: SeverityFailed},
		{name: "image back-off", event: ev("Pod", "Normal", "BackOff", `Back-off pulling image "ghcr.io/x:1"`), wantKind: LogNoEquipment, wantSev: SeverityFailed},
		{name: "image pull failed", event: ev("Pod", "Warning", "Failed", "Failed to pull image ..."), wantKind: LogNoEquipment, wantSev: SeverityFailed},
		{name: "pulling", event: ev("Pod", "Normal", "Pulling", "Pulling image ghcr.io/x:1"), wantKind: LogRising, wantSev: SeverityPending},
		{name: "no room", event: ev("Pod", "Warning", "FailedScheduling", "0/1 nodes are available"), wantKind: LogNoRoom, wantSev: SeverityPending},
		{name: "probe", event: ev("Pod", "Warning", "Unhealthy", "Readiness probe failed"), wantKind: LogUnhealthy, wantSev: SeverityPending},
		{name: "other pod warning", event: ev("Pod", "Warning", "FailedMount", "MountVolume.SetUp failed"), wantKind: LogWarning, wantSev: SeverityFailed},
		{name: "routine pod event", event: ev("Pod", "Normal", "Started", "Started container api"), wantSkip: true},
		{name: "killing", event: ev("Pod", "Normal", "Killing", "Stopping container"), wantSkip: true},
		{name: "node ready", event: ev("Node", "Normal", "NodeReady", "Node m920q status is now: NodeReady"), wantKind: LogNodeReady, wantSev: SeverityOK},
		{name: "node not ready", event: ev("Node", "Normal", "NodeNotReady", "Node m920q status is now: NodeNotReady"), wantKind: LogNodeNotReady, wantSev: SeverityFailed},
		{name: "node joined", event: ev("Node", "Normal", "RegisteredNode", "Node m920q event: Registered"), wantKind: LogNodeJoined, wantSev: SeverityOK},
		{name: "cert issued", event: ev("Certificate", "Normal", "Issuing", "The certificate has been successfully issued"), wantKind: LogCertIssued, wantSev: SeverityOK},
		{name: "cert routine", event: ev("Certificate", "Normal", "Issuing", "Issuing certificate as Secret does not exist"), wantSkip: true},
		{name: "deployment warning", event: ev("ReplicaSet", "Warning", "FailedCreate", "quota exceeded"), wantKind: LogWarning, wantSev: SeverityFailed},
		{name: "deployment normal", event: ev("Deployment", "Normal", "ScalingReplicaSet", "Scaled up"), wantSkip: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := TranslateEvent(tt.event)
			if ok == tt.wantSkip {
				t.Fatalf("ok = %v, wantSkip %v", ok, tt.wantSkip)
			}
			if ok && (got.Kind != tt.wantKind || got.Severity != tt.wantSev || got.Object != strings.ToLower(tt.event.Kind)+"/x" || got.Count != 1) {
				t.Errorf("entry = %+v", got)
			}
		})
	}
}

func TestRevisionEntries(t *testing.T) {
	w := Workload{Kind: KindDeployment, Namespace: "logiq", Name: "logiq-api", UID: "api"}
	revs := []Revision{
		{OwnerUID: "api", CreatedAt: now.Add(-30 * 24 * time.Hour), Image: "api:1.4.0"}, // too old to show
		{OwnerUID: "api", CreatedAt: now.Add(-2 * time.Hour), Image: "api:1.4.2"},       // new version
		{OwnerUID: "api", CreatedAt: now.Add(-time.Hour), Image: "api:1.4.2"},           // restart
		{OwnerUID: "gone", CreatedAt: now.Add(-time.Hour), Image: "x:1"},                // owner unknown
	}
	got := revisionEntries(revs, map[string]Workload{"api": w}, map[string]string{"api": "logiq/logiq"}, now)
	got = sortLog(got)

	if len(got) != 2 {
		t.Fatalf("entries = %+v", got)
	}
	if got[0].Kind != LogRenewed || got[1].Kind != LogPromoted || got[1].Level != "1.4.2" {
		t.Errorf("entries = %+v", got)
	}
	if got[1].Object != "deployment/logiq-api" || got[1].AppID != "logiq/logiq" {
		t.Errorf("entry = %+v", got[1])
	}
}

func TestBuildLog(t *testing.T) {
	lbl := map[string]string{LabelPartOf: "logiq"}
	in := Input{
		Now:  now,
		Pods: []*corev1.Pod{pod("logiq", "api-0", lbl, corev1.PodRunning, false, "api:1")},
		Events: []Event{
			{At: now.Add(-time.Minute), Type: "Warning", Reason: "BackOff", Note: "Back-off restarting failed container", Kind: "Pod", Namespace: "logiq", Name: "api-0", Count: 7},
			{At: now.Add(-2 * time.Minute), Type: "Normal", Reason: "Started", Kind: "Pod", Namespace: "logiq", Name: "api-0"},
			{At: now.Add(-3 * time.Minute), Type: "Normal", Reason: "NodeReady", Kind: "Node", Name: "m920q"},
		},
		Audit: []audit.Entry{
			{At: now.Add(-30 * time.Second), Action: audit.ActionDismiss, App: "gamelogg/gamelogg", OK: true, Changed: []string{"deployment/gamelogg"}},
		},
	}
	got := Build(in).Log

	if len(got) != 3 {
		t.Fatalf("log = %+v", got)
	}
	// Newest first: the dismissed app (gone, so named by its key), the crash, the node.
	if got[0].Kind != LogAction || got[0].AppName != "gamelogg" || got[0].Initials != "GA" {
		t.Errorf("audit entry = %+v", got[0])
	}
	if got[1].Kind != LogCrashed || got[1].AppID != "logiq/logiq" || got[1].Count != 7 {
		t.Errorf("crash entry = %+v", got[1])
	}
	if got[2].Kind != LogNodeReady || got[2].Node != "m920q" || got[2].AppID != "" {
		t.Errorf("node entry = %+v", got[2])
	}
}

func TestSortLogLimit(t *testing.T) {
	var many []LogEntry
	for i := range LogLimit + 10 {
		many = append(many, LogEntry{At: now.Add(time.Duration(i) * time.Second)})
	}
	got := sortLog(many)
	if len(got) != LogLimit || !got[0].At.Equal(now.Add(time.Duration(LogLimit+9)*time.Second)) {
		t.Errorf("len %d, first %v", len(got), got[0].At)
	}
}

func TestAuditEntryFindsCharacterByNamespace(t *testing.T) {
	in := Input{
		Now:   now,
		Pods:  []*corev1.Pod{pod("courses", "portal-0", nil, corev1.PodRunning, true, "portal:1")},
		Audit: []audit.Entry{{At: now, Action: audit.ActionRenew, Namespace: "courses", Target: "certificate/kursy-tls", OK: true}},
	}
	got := Build(in).Log
	if len(got) != 1 || got[0].AppID != "courses/courses" || got[0].Object != "certificate/kursy-tls" {
		t.Errorf("log = %+v", got)
	}
}
