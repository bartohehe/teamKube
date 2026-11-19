package party

import (
	"slices"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
)

// AnnotationModel names the hardware of a node, e.g. "ThinkCentre M920q".
const AnnotationModel = "druzyna/model"

// Disk is the usage of a node's root filesystem, from the kubelet's
// stats/summary.
type Disk struct {
	UsedBytes     int64
	CapacityBytes int64
}

// NodeView is one camp.
type NodeView struct {
	Name  string `json:"name"`
	Ready bool   `json:"ready"`
	// Since is when the Ready condition last changed: how long the node has
	// been up (or down).
	Since *time.Time `json:"since"`
	// Model is the druzyna/model annotation, or the OS image.
	Model string `json:"model"`
	// CPU (millicores) and Memory (bytes) against allocatable; nil without
	// metrics. Disk (bytes) against capacity; nil without stats.
	CPU    *Resource `json:"cpu"`
	Memory *Resource `json:"memory"`
	Disk   *Resource `json:"disk"`
	// Pods counts pods placed on the node against its pod capacity.
	Pods PodSlots `json:"pods"`
}

// PodSlots is pods on a node out of the pods it can take.
type PodSlots struct {
	Used     int `json:"used"`
	Capacity int `json:"capacity"`
}

// NodeViews describes every node, sorted by name.
func NodeViews(nodes []*corev1.Node, pods []*corev1.Pod, usage map[string]Usage, disk map[string]Disk) []NodeView {
	podsOn := map[string]int{}
	for _, p := range pods {
		if p.Spec.NodeName != "" && CountsForHP(p) {
			podsOn[p.Spec.NodeName]++
		}
	}

	out := make([]NodeView, 0, len(nodes))
	for _, n := range nodes {
		v := NodeView{
			Name:  n.Name,
			Model: strings.TrimSpace(n.Annotations[AnnotationModel]),
			Pods:  PodSlots{Used: podsOn[n.Name], Capacity: int(n.Status.Allocatable.Pods().Value())},
		}
		if v.Model == "" {
			v.Model = n.Status.NodeInfo.OSImage
		}
		for _, c := range n.Status.Conditions {
			if c.Type == corev1.NodeReady {
				v.Ready = c.Status == corev1.ConditionTrue
				if !c.LastTransitionTime.IsZero() {
					t := c.LastTransitionTime.Time
					v.Since = &t
				}
			}
		}
		if u, ok := usage[n.Name]; ok {
			v.CPU = &Resource{Usage: u.CPUMilli, Of: n.Status.Allocatable.Cpu().MilliValue(), Basis: BasisLimit}
			v.Memory = &Resource{Usage: u.MemoryBytes, Of: n.Status.Allocatable.Memory().Value(), Basis: BasisLimit}
		}
		if d, ok := disk[n.Name]; ok && d.CapacityBytes > 0 {
			v.Disk = &Resource{Usage: d.UsedBytes, Of: d.CapacityBytes, Basis: BasisLimit}
		}
		out = append(out, v)
	}
	slices.SortFunc(out, func(a, b NodeView) int { return strings.Compare(a.Name, b.Name) })
	return out
}
