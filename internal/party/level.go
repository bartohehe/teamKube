package party

import (
	"slices"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
)

// annotationDefaultContainer is the standard annotation kubectl uses to pick
// a container in multi-container pods; we honor it for the "main" one.
const annotationDefaultContainer = "kubectl.kubernetes.io/default-container"

// ImageLevel returns the level shown for an image reference: its tag, or
// for "latest" and digest-only references either "latest" or the first
// seven characters of the digest.
//
//	ghcr.io/me/app:1.4.2         -> 1.4.2
//	registry:5000/app            -> latest
//	app@sha256:4f1c2e...         -> 4f1c2e9
//	app:latest@sha256:4f1c2e...  -> 4f1c2e9
func ImageLevel(image string) string {
	name, digest, _ := strings.Cut(image, "@")

	// The tag follows the last ':' only if that ':' comes after the last
	// '/'; otherwise the ':' belongs to a registry port.
	tag := ""
	if i := strings.LastIndex(name, ":"); i > strings.LastIndex(name, "/") {
		tag = name[i+1:]
	}

	if tag != "" && tag != "latest" {
		return tag
	}
	if digest != "" {
		_, hex, found := strings.Cut(digest, ":")
		if !found {
			hex = digest
		}
		if len(hex) > 7 {
			hex = hex[:7]
		}
		return hex
	}
	return "latest"
}

// kindOrder ranks workload kinds when no workload is clearly the main one.
var kindOrder = map[WorkloadKind]int{
	KindDeployment:  0,
	KindStatefulSet: 1,
	KindDaemonSet:   2,
	KindCronJob:     3,
}

// MainWorkload picks the workload whose image gives the character its
// level: the one named like the group key, otherwise the first Deployment
// alphabetically (then StatefulSet, DaemonSet, CronJob). It returns nil for
// an empty slice.
func MainWorkload(workloads []Workload, key string) *Workload {
	if len(workloads) == 0 {
		return nil
	}
	sorted := slices.Clone(workloads)
	slices.SortFunc(sorted, func(a, b Workload) int {
		if d := kindOrder[a.Kind] - kindOrder[b.Kind]; d != 0 {
			return d
		}
		return strings.Compare(a.Name, b.Name)
	})
	for i := range sorted {
		if sorted[i].Name == key {
			return &sorted[i]
		}
	}
	return &sorted[0]
}

// MainContainer returns the container named by the default-container
// annotation, or the first container. It returns nil for an empty spec.
func MainContainer(annotations map[string]string, spec *corev1.PodSpec) *corev1.Container {
	if name := annotations[annotationDefaultContainer]; name != "" {
		for i := range spec.Containers {
			if spec.Containers[i].Name == name {
				return &spec.Containers[i]
			}
		}
	}
	if len(spec.Containers) == 0 {
		return nil
	}
	return &spec.Containers[0]
}

// LastPromotion returns the creation time of the newest revision owned by
// one of the given workloads, or nil when there is none.
//
// Deployments record rollouts as ReplicaSets; StatefulSets and DaemonSets
// as ControllerRevisions. Both arrive here as Revision values.
func LastPromotion(owners map[types.UID]bool, revisions []Revision) *time.Time {
	var newest *time.Time
	for i := range revisions {
		r := &revisions[i]
		if !owners[r.OwnerUID] {
			continue
		}
		if newest == nil || r.CreatedAt.After(*newest) {
			t := r.CreatedAt
			newest = &t
		}
	}
	return newest
}
