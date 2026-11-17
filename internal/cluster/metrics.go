package cluster

import (
	"context"
	"maps"
	"time"

	metricsv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"

	"github.com/bartohehe/teamkube/internal/party"
)

// pollMetrics refreshes pod usage every MetricsInterval until ctx is done.
func (c *Cluster) pollMetrics(ctx context.Context) {
	ticker := time.NewTicker(MetricsInterval)
	defer ticker.Stop()
	failing := false

	for {
		usage, err := c.fetchUsage(ctx)
		switch {
		case err != nil && ctx.Err() == nil:
			if !failing {
				c.log.Warn("pod metrics unavailable", "err", err)
			}
			failing = true
			// Old numbers would look current; show "no data" instead.
			c.setUsage(map[string]party.Usage{})
		case err == nil:
			if failing {
				c.log.Info("pod metrics available again")
			}
			failing = false
			c.setUsage(usage)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (c *Cluster) fetchUsage(ctx context.Context) (map[string]party.Usage, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	list, err := c.podMetrics(ctx)
	if err != nil {
		return nil, err
	}
	return podUsage(list.Items), nil
}

// setUsage stores new usage and signals a change when it differs.
func (c *Cluster) setUsage(usage map[string]party.Usage) {
	c.usageMu.Lock()
	changed := c.usage == nil || !maps.Equal(c.usage, usage)
	c.usage = usage
	c.usageMu.Unlock()
	if changed {
		c.notify()
	}
}

// podUsage sums container usage per pod: CPU in millicores, memory in bytes.
func podUsage(items []metricsv1beta1.PodMetrics) map[string]party.Usage {
	out := make(map[string]party.Usage, len(items))
	for i := range items {
		m := &items[i]
		var u party.Usage
		for _, c := range m.Containers {
			u.CPUMilli += c.Usage.Cpu().MilliValue()
			u.MemoryBytes += c.Usage.Memory().Value()
		}
		out[party.PodKey(m.Namespace, m.Name)] = u
	}
	return out
}
