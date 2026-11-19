package cluster

import (
	"context"
	"encoding/json"
	"maps"
	"time"

	metricsv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"

	"github.com/bartohehe/teamkube/internal/party"
)

// DiskInterval is how often node disk usage is read. Disks fill slowly,
// and every read goes through the API server to the kubelet.
const DiskInterval = time.Minute

// pollMetrics refreshes pod and node usage every MetricsInterval until ctx
// is done.
func (c *Cluster) pollMetrics(ctx context.Context) {
	ticker := time.NewTicker(MetricsInterval)
	defer ticker.Stop()
	failing := false

	for {
		pods, nodes, err := c.fetchUsage(ctx)
		switch {
		case err != nil && ctx.Err() == nil:
			if !failing {
				c.log.Warn("metrics unavailable", "err", err)
			}
			failing = true
			// Old numbers would look current; show "no data" instead.
			c.setUsage(map[string]party.Usage{}, map[string]party.Usage{})
		case err == nil:
			if failing {
				c.log.Info("metrics available again")
			}
			failing = false
			c.setUsage(pods, nodes)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (c *Cluster) fetchUsage(ctx context.Context) (pods, nodes map[string]party.Usage, err error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	podList, err := c.podMetrics(ctx)
	if err != nil {
		return nil, nil, err
	}
	nodes = map[string]party.Usage{}
	if c.nodeMetrics != nil {
		nodeList, err := c.nodeMetrics(ctx)
		if err != nil {
			return nil, nil, err
		}
		nodes = nodeUsage(nodeList.Items)
	}
	return podUsage(podList.Items), nodes, nil
}

// setUsage stores new usage and signals a change when it differs.
func (c *Cluster) setUsage(pods, nodes map[string]party.Usage) {
	c.usageMu.Lock()
	changed := c.usage == nil || !maps.Equal(c.usage, pods) || !maps.Equal(c.nodeUsage, nodes)
	c.usage, c.nodeUsage = pods, nodes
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

func nodeUsage(items []metricsv1beta1.NodeMetrics) map[string]party.Usage {
	out := make(map[string]party.Usage, len(items))
	for i := range items {
		m := &items[i]
		out[m.Name] = party.Usage{CPUMilli: m.Usage.Cpu().MilliValue(), MemoryBytes: m.Usage.Memory().Value()}
	}
	return out
}

// statsSummary is the part of the kubelet's /stats/summary the panel reads:
// the node's root filesystem.
type statsSummary struct {
	Node struct {
		Fs struct {
			UsedBytes     *int64 `json:"usedBytes"`
			CapacityBytes *int64 `json:"capacityBytes"`
		} `json:"fs"`
	} `json:"node"`
}

// parseDisk reads disk usage from a stats/summary response.
func parseDisk(body []byte) (party.Disk, bool) {
	var s statsSummary
	if err := json.Unmarshal(body, &s); err != nil || s.Node.Fs.UsedBytes == nil || s.Node.Fs.CapacityBytes == nil {
		return party.Disk{}, false
	}
	return party.Disk{UsedBytes: *s.Node.Fs.UsedBytes, CapacityBytes: *s.Node.Fs.CapacityBytes}, true
}

// pollDisk reads every node's disk usage every DiskInterval.
func (c *Cluster) pollDisk(ctx context.Context) {
	// The node list comes from the cache, so wait until it is filled.
	for !c.Synced() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(100 * time.Millisecond):
		}
	}

	ticker := time.NewTicker(DiskInterval)
	defer ticker.Stop()
	warned := map[string]bool{}

	for {
		{
			disk := map[string]party.Disk{}
			nodes, _ := c.nodes.List(everything)
			for _, n := range nodes {
				reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
				body, err := c.nodeStats(reqCtx, n.Name)
				cancel()
				if err != nil {
					if !warned[n.Name] && ctx.Err() == nil {
						c.log.Warn("node disk stats unavailable", "node", n.Name, "err", err)
						warned[n.Name] = true
					}
					continue
				}
				if d, ok := parseDisk(body); ok {
					disk[n.Name] = d
					warned[n.Name] = false
				}
			}
			c.usageMu.Lock()
			changed := !maps.Equal(c.nodeDisk, disk)
			c.nodeDisk = disk
			c.usageMu.Unlock()
			if changed {
				c.notify()
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
