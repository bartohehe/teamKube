package cluster

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"

	"github.com/bartohehe/teamkube/internal/party"
)

// Pod returns a pod from the informer cache. Callers must not modify it:
// cached objects are shared.
func (c *Cluster) Pod(namespace, name string) (*corev1.Pod, error) {
	return c.pods.Pods(namespace).Get(name)
}

// Workloads returns the workloads of the character namespace/key from the
// informer cache, grouped by the same rule as the snapshot.
func (c *Cluster) Workloads(namespace, key string) ([]party.Workload, error) {
	all := labels.Everything()
	deps, err := c.deployments.Deployments(namespace).List(all)
	if err != nil {
		return nil, err
	}
	stss, err := c.statefuls.StatefulSets(namespace).List(all)
	if err != nil {
		return nil, err
	}
	dss, err := c.daemons.DaemonSets(namespace).List(all)
	if err != nil {
		return nil, err
	}
	cjs, err := c.cronJobs.CronJobs(namespace).List(all)
	if err != nil {
		return nil, err
	}
	return party.WorkloadsOf(workloads(deps, stss, dss, cjs), namespace, key), nil
}
