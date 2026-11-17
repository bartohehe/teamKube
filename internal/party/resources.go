package party

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

// Resource bases.
const (
	BasisLimit   = "limit"
	BasisRequest = "request"
)

// PodKey is the key of a pod in Input.Usage.
func PodKey(namespace, name string) string { return namespace + "/" + name }

// ResourceStat sums the measured usage of the running pods and compares it
// with their limits. When not every container has a limit, it uses requests
// instead; when not every container has a request either, it reports the
// usage alone (Of = 0).
//
// It returns nil when there is nothing to show: no metrics API (usage is
// nil) or no sample for any running pod.
func ResourceStat(pods []*corev1.Pod, usage map[string]Usage, name corev1.ResourceName) *Resource {
	if usage == nil {
		return nil
	}

	var used, limits, requests int64
	sampled := false
	allLimits, allRequests := true, true

	for _, pod := range pods {
		if pod.Status.Phase != corev1.PodRunning {
			continue
		}
		u, ok := usage[PodKey(pod.Namespace, pod.Name)]
		if !ok {
			continue
		}
		sampled = true
		if name == corev1.ResourceCPU {
			used += u.CPUMilli
		} else {
			used += u.MemoryBytes
		}

		for _, c := range pod.Spec.Containers {
			if q, ok := c.Resources.Limits[name]; ok {
				limits += quantity(name, q)
			} else {
				allLimits = false
			}
			if q, ok := c.Resources.Requests[name]; ok {
				requests += quantity(name, q)
			} else {
				allRequests = false
			}
		}
	}

	if !sampled {
		return nil
	}
	switch {
	case allLimits && limits > 0:
		return &Resource{Usage: used, Of: limits, Basis: BasisLimit}
	case allRequests && requests > 0:
		return &Resource{Usage: used, Of: requests, Basis: BasisRequest}
	default:
		return &Resource{Usage: used}
	}
}

// quantity converts CPU to millicores and everything else to plain units
// (bytes for memory and storage).
func quantity(name corev1.ResourceName, q resource.Quantity) int64 {
	if name == corev1.ResourceCPU {
		return q.MilliValue()
	}
	return q.Value()
}
