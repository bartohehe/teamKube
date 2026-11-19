// Package party turns Kubernetes objects into the party screen: characters
// (applications), their squads (pods), status effects and the journey
// summary.
//
// Everything here is a pure function of its input. The package never talks
// to the API server, so each rule can be tested with plain structs.
package party

import (
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"

	"github.com/bartohehe/teamkube/internal/audit"
)

// Snapshot is the whole state the frontend renders. It is sent as JSON by
// /api/snapshot and on every change over /api/stream.
//
// It deliberately holds no Polish text: the backend sends kinds, reasons and
// numbers, and the frontend phrases them (web/src/text).
type Snapshot struct {
	Journey Journey `json:"journey"`
	Apps    []App   `json:"apps"`
	// System lists pods from the system namespaces (Zaplecze in the camp).
	System       []Pod        `json:"system"`
	Capabilities Capabilities `json:"capabilities"`
	// Nodes are the camps.
	Nodes []NodeView `json:"nodes"`
	// Places are the addresses of the map, sorted by host.
	Places []Place `json:"places"`
	// Log is the Dziennik: cluster events and panel actions, newest first.
	Log []LogEntry `json:"log"`
}

// Capabilities reports optional cluster APIs. The UI hides or degrades the
// parts that depend on a missing one.
type Capabilities struct {
	Metrics     bool `json:"metrics"`
	GatewayAPI  bool `json:"gatewayApi"`
	CertManager bool `json:"certManager"`
}

// Journey feeds the "W drodze" panel.
type Journey struct {
	// Since is when the oldest node became Ready, nil when no node is Ready.
	Since *time.Time `json:"since"`
	Nodes int        `json:"nodes"`
	Apps  int        `json:"apps"`
	// Pods counts every pod in the cluster except completed ones.
	Pods int `json:"pods"`
	// Trouble counts pods in trouble, system pods included.
	Trouble int `json:"trouble"`
}

// App is one character: a group of workloads and pods.
type App struct {
	// ID is "<namespace>/<group key>" and is unique in the cluster.
	ID        string `json:"id"`
	Namespace string `json:"namespace"`
	Key       string `json:"key"`
	Name      string `json:"name"`
	Initials  string `json:"initials"`
	// ColorIndex is a portrait palette index (0-7) from the druzyna/color
	// annotation. Nil means "derive the color from the name".
	ColorIndex *int `json:"colorIndex"`
	// Level is the image tag of the main container, "latest" or a short
	// digest. Empty when the app has no containers at all.
	Level string `json:"level"`
	// PromotedAt is the newest ReplicaSet or ControllerRevision.
	PromotedAt *time.Time `json:"promotedAt"`
	HP         HP         `json:"hp"`
	// Effects are the distinct status effects of the squad, worst first.
	Effects   []Effect  `json:"effects"`
	Trouble   int       `json:"trouble"`
	Addresses []Address `json:"addresses"`
	Pods      []Pod     `json:"pods"`

	// CPU (millicores) and Memory (bytes) of the running pods. Nil means
	// "no data": metrics-server is missing or has no samples yet.
	CPU    *Resource `json:"cpu"`
	Memory *Resource `json:"memory"`

	// Equipment (Ekwipunek).
	Images  []string `json:"images"`
	Volumes []Volume `json:"volumes"`
	// Secrets counts distinct Secrets referenced by the pod specs. Their
	// contents are never read.
	Secrets int `json:"secrets"`

	// Workloads are the controllers Odnów siły restarts and Odpraw deletes.
	Workloads []WorkloadRef `json:"workloads"`
}

// Resource is the usage of one resource against limits or requests.
type Resource struct {
	Usage int64 `json:"usage"`
	// Of is the sum of limits (or requests); 0 when neither is set on
	// every container, and then Basis is empty and no bar is drawn.
	Of    int64  `json:"of"`
	Basis string `json:"basis"` // "limit", "request" or ""
}

// Volume is a PersistentVolumeClaim used by a character.
type Volume struct {
	Name string `json:"name"`
	// Bytes is the bound capacity, or the requested size while pending.
	Bytes int64 `json:"bytes"`
}

// Usage is the measured CPU and memory of one pod.
type Usage struct {
	CPUMilli    int64
	MemoryBytes int64
}

// Container is a container of a pod, for picking whose log to read.
type Container struct {
	Name string `json:"name"`
	// Crashed is true when the previous run of the container failed, so
	// its log (previous=true) explains the crash.
	Crashed bool `json:"crashed"`
}

// HP is ready pods out of all pods that should be running.
type HP struct {
	Ready int `json:"ready"`
	Total int `json:"total"`
}

// Address is a host name exposed by an Ingress or an HTTPRoute.
type Address struct {
	Host string `json:"host"`
	URL  string `json:"url"`
}

// Pod is one member of a squad.
type Pod struct {
	Name      string    `json:"name"`
	Namespace string    `json:"namespace"`
	Node      string    `json:"node"`
	Ready     bool      `json:"ready"`
	Restarts  int32     `json:"restarts"`
	CreatedAt time.Time `json:"createdAt"`
	// Effect is nil for a healthy pod.
	Effect *Effect `json:"effect"`
	// Since is when the pod entered its current state.
	Since      time.Time   `json:"since"`
	Trouble    bool        `json:"trouble"`
	Containers []Container `json:"containers"`
	// Owned is true when a controller (ReplicaSet, StatefulSet, Job...) owns
	// the pod and will create a new one after Wskrześ.
	Owned bool `json:"owned"`
}

// Severity decides the color of an effect chip.
type Severity string

// Severities from DESIGN.md ("Efekty statusu").
const (
	SeverityFailed  Severity = "failed"
	SeverityPending Severity = "pending"
	SeverityStopped Severity = "stopped"
	// SeverityOK marks log entries that are good news.
	SeverityOK Severity = "ok"
)

// EffectKind names a status effect. The frontend maps it to a Polish word.
type EffectKind string

// Effects from DESIGN.md ("Efekty statusu").
const (
	EffectUnconscious   EffectKind = "unconscious"   // Nieprzytomny
	EffectNoEquipment   EffectKind = "noEquipment"   // Brak ekwipunku
	EffectExhausted     EffectKind = "exhausted"     // Wyczerpany
	EffectBadlyEquipped EffectKind = "badlyEquipped" // Źle wyposażony
	EffectRising        EffectKind = "rising"        // Wstaje
	EffectNoRoom        EffectKind = "noRoom"        // Brak miejsca w obozie
	EffectResting       EffectKind = "resting"       // Odpoczywa
)

// Effect is a status effect with the raw Kubernetes reason behind it.
type Effect struct {
	Kind     EffectKind `json:"kind"`
	Severity Severity   `json:"severity"`
	Reason   string     `json:"reason"`
}

// WorkloadKind is the kind of a pod controller.
type WorkloadKind string

// Workload kinds a character can own.
const (
	KindDeployment  WorkloadKind = "Deployment"
	KindStatefulSet WorkloadKind = "StatefulSet"
	KindDaemonSet   WorkloadKind = "DaemonSet"
	KindCronJob     WorkloadKind = "CronJob"
)

// Workload is the common shape of Deployments, StatefulSets, DaemonSets
// and CronJobs, so the rules do not need four copies of the same logic.
type Workload struct {
	Kind        WorkloadKind
	Namespace   string
	Name        string
	UID         types.UID
	Labels      map[string]string
	Annotations map[string]string
	Template    corev1.PodTemplateSpec
	// ClaimTemplates are StatefulSet volumeClaimTemplates names.
	ClaimTemplates []string
}

// Revision is a ReplicaSet or ControllerRevision: a recorded rollout.
type Revision struct {
	OwnerUID  types.UID
	CreatedAt time.Time
	// Name of the ReplicaSet or ControllerRevision.
	Name string
	// Image of the main container, known for ReplicaSets only.
	Image string
}

// Route is an Ingress or HTTPRoute reduced to what the party screen needs.
type Route struct {
	Namespace string
	Labels    map[string]string
	Hosts     []RouteHost
	// Services are the backend Service names in the same namespace.
	Services []string
}

// RouteHost is one host name of a route.
type RouteHost struct {
	Host string
	// Secure is true when the host is served over TLS.
	Secure bool
	// SecretName is the TLS Secret of an Ingress host, which links it to
	// the cert-manager Certificate that fills that Secret.
	SecretName string
}

// Input is everything Build needs, read from the informer caches.
type Input struct {
	Now time.Time
	// TroubleAfter is how long a pod may stay "rising" before it counts
	// as trouble.
	TroubleAfter time.Duration
	Capabilities Capabilities

	Namespaces []*corev1.Namespace
	Nodes      []*corev1.Node
	Pods       []*corev1.Pod
	Services   []*corev1.Service
	Workloads  []Workload
	Revisions  []Revision
	Routes     []Route
	Claims     []*corev1.PersistentVolumeClaim
	// Usage maps "<namespace>/<pod>" to measured usage. Nil when the
	// metrics API is not available.
	Usage map[string]Usage

	// NodeUsage maps node name to measured usage (metrics API).
	NodeUsage map[string]Usage
	// NodeDisk maps node name to its root filesystem usage.
	NodeDisk     map[string]Disk
	Certificates []Certificate
	Events       []Event
	Audit        []audit.Entry
}
