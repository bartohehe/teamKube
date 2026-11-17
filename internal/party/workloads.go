package party

import (
	"cmp"
	"slices"
	"strings"
)

// WorkloadRef names one controller of a character, e.g. Deployment logiq-api.
type WorkloadRef struct {
	Kind WorkloadKind `json:"kind"`
	Name string       `json:"name"`
}

// String formats the ref like kubectl: "deployment/logiq-api".
func (r WorkloadRef) String() string {
	return strings.ToLower(string(r.Kind)) + "/" + r.Name
}

// Restartable reports whether "Odnów siły" (a rollout restart) applies to
// the kind. CronJobs have no running pods to restart.
func (k WorkloadKind) Restartable() bool {
	return k == KindDeployment || k == KindStatefulSet || k == KindDaemonSet
}

// WorkloadsOf returns the workloads of the character namespace/key, using
// the same grouping rule as Build. System namespaces have no characters.
func WorkloadsOf(workloads []Workload, namespace, key string) []Workload {
	if IsSystemNamespace(namespace) {
		return nil
	}
	var out []Workload
	for _, w := range workloads {
		if w.Namespace == namespace && GroupKey(w.Namespace, w.Labels, w.Template.Labels) == key {
			out = append(out, w)
		}
	}
	sortWorkloads(out)
	return out
}

// workloadRefs lists workloads in a stable order: by kind, then name.
func workloadRefs(workloads []Workload) []WorkloadRef {
	sorted := slices.Clone(workloads)
	sortWorkloads(sorted)
	out := make([]WorkloadRef, 0, len(sorted))
	for _, w := range sorted {
		out = append(out, WorkloadRef{Kind: w.Kind, Name: w.Name})
	}
	return out
}

func sortWorkloads(ws []Workload) {
	slices.SortFunc(ws, func(a, b Workload) int {
		return cmp.Or(kindOrder[a.Kind]-kindOrder[b.Kind], strings.Compare(a.Name, b.Name))
	})
}
