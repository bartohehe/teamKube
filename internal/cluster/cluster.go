package cluster

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/dynamic/dynamicinformer"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	appslisters "k8s.io/client-go/listers/apps/v1"
	batchlisters "k8s.io/client-go/listers/batch/v1"
	corelisters "k8s.io/client-go/listers/core/v1"
	eventslisters "k8s.io/client-go/listers/events/v1"
	networkinglisters "k8s.io/client-go/listers/networking/v1"
	"k8s.io/client-go/tools/cache"
	metricsv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"

	"github.com/bartohehe/teamkube/internal/party"
)

// Gateway API resources, read through the dynamic client because their Go
// types live outside client-go.
var (
	httpRoutesGVR = schema.GroupVersionResource{Group: "gateway.networking.k8s.io", Version: "v1", Resource: "httproutes"}
	gatewaysGVR   = schema.GroupVersionResource{Group: "gateway.networking.k8s.io", Version: "v1", Resource: "gateways"}
	// CertificatesGVR is cert-manager's Certificate, also read dynamically.
	CertificatesGVR = schema.GroupVersionResource{Group: "cert-manager.io", Version: "v1", Resource: "certificates"}
)

// Cluster watches the API server and serves its state from memory.
//
// SharedInformerFactory runs one watch per resource type and keeps a local
// copy of every object (the cache). Listers read from that cache, so
// building a snapshot never calls the API server.
type Cluster struct {
	log         *slog.Logger
	caps        party.Capabilities
	client      kubernetes.Interface
	podMetrics  PodMetricsFunc
	nodeMetrics NodeMetricsFunc
	nodeStats   NodeStatsFunc

	factory    informers.SharedInformerFactory
	dynFactory dynamicinformer.DynamicSharedInformerFactory // nil without Gateway API and cert-manager

	synced  atomic.Bool
	changes chan struct{}

	// usage is replaced as a whole by the metrics poller, never modified
	// in place, so readers may keep the map after unlocking.
	usageMu   sync.RWMutex
	usage     map[string]party.Usage
	nodeUsage map[string]party.Usage
	nodeDisk  map[string]party.Disk

	namespaces  corelisters.NamespaceLister
	nodes       corelisters.NodeLister
	pods        corelisters.PodLister
	services    corelisters.ServiceLister
	deployments appslisters.DeploymentLister
	statefuls   appslisters.StatefulSetLister
	daemons     appslisters.DaemonSetLister
	replicaSets appslisters.ReplicaSetLister
	revisions   appslisters.ControllerRevisionLister
	cronJobs    batchlisters.CronJobLister
	ingresses   networkinglisters.IngressLister
	claims      corelisters.PersistentVolumeClaimLister
	events      eventslisters.EventLister
	httpRoutes  cache.GenericLister
	gateways    cache.GenericLister
	certs       cache.GenericLister
}

// NodeMetricsFunc lists node usage from metrics.k8s.io.
type NodeMetricsFunc func(ctx context.Context) (*metricsv1beta1.NodeMetricsList, error)

// NodeStatsFunc returns the kubelet's /stats/summary of a node, fetched
// through the API server proxy (nodes/{name}/proxy/stats/summary).
type NodeStatsFunc func(ctx context.Context, node string) ([]byte, error)

// PodMetricsFunc lists pod usage from metrics.k8s.io. The metrics API has
// no watch, so the cluster polls it.
type PodMetricsFunc func(ctx context.Context) (*metricsv1beta1.PodMetricsList, error)

// MetricsInterval is how often pod metrics are polled. metrics-server
// itself scrapes the kubelets about every 15 seconds.
const MetricsInterval = 15 * time.Second

// Options configures New.
type Options struct {
	Log    *slog.Logger
	Client kubernetes.Interface
	// Dynamic reads Gateway API objects; may be nil without Gateway API.
	Dynamic dynamic.Interface
	// PodMetrics and NodeMetrics are used when Capabilities.Metrics is true.
	PodMetrics  PodMetricsFunc
	NodeMetrics NodeMetricsFunc
	// NodeStats reads node disk usage; nil disables it.
	NodeStats    NodeStatsFunc
	Capabilities party.Capabilities
}

// New registers the informers. Nothing talks to the API server until Start.
func New(opts Options) (*Cluster, error) {
	client, dyn, caps := opts.Client, opts.Dynamic, opts.Capabilities
	if opts.PodMetrics == nil {
		caps.Metrics = false
	}
	c := &Cluster{
		log:         opts.Log,
		caps:        caps,
		client:      client,
		podMetrics:  opts.PodMetrics,
		nodeMetrics: opts.NodeMetrics,
		nodeStats:   opts.NodeStats,
		// Buffer of one: many events in a row collapse into one pending
		// "something changed" signal.
		changes: make(chan struct{}, 1),
		// Resync 0: no periodic re-delivery of unchanged objects.
		factory: informers.NewSharedInformerFactoryWithOptions(client, 0, informers.WithTransform(stripManagedFields)),
	}

	f := c.factory
	c.namespaces = f.Core().V1().Namespaces().Lister()
	c.nodes = f.Core().V1().Nodes().Lister()
	c.pods = f.Core().V1().Pods().Lister()
	c.services = f.Core().V1().Services().Lister()
	c.deployments = f.Apps().V1().Deployments().Lister()
	c.statefuls = f.Apps().V1().StatefulSets().Lister()
	c.daemons = f.Apps().V1().DaemonSets().Lister()
	c.replicaSets = f.Apps().V1().ReplicaSets().Lister()
	c.revisions = f.Apps().V1().ControllerRevisions().Lister()
	c.cronJobs = f.Batch().V1().CronJobs().Lister()
	c.ingresses = f.Networking().V1().Ingresses().Lister()
	c.claims = f.Core().V1().PersistentVolumeClaims().Lister()
	c.events = f.Events().V1().Events().Lister()

	shared := []cache.SharedIndexInformer{
		f.Core().V1().Namespaces().Informer(),
		f.Core().V1().Nodes().Informer(),
		f.Core().V1().Pods().Informer(),
		f.Core().V1().Services().Informer(),
		f.Apps().V1().Deployments().Informer(),
		f.Apps().V1().StatefulSets().Informer(),
		f.Apps().V1().DaemonSets().Informer(),
		f.Apps().V1().ReplicaSets().Informer(),
		f.Apps().V1().ControllerRevisions().Informer(),
		f.Batch().V1().CronJobs().Informer(),
		f.Networking().V1().Ingresses().Informer(),
		f.Core().V1().PersistentVolumeClaims().Informer(),
		f.Events().V1().Events().Informer(),
	}

	if dyn != nil && (caps.GatewayAPI || caps.CertManager) {
		c.dynFactory = dynamicinformer.NewDynamicSharedInformerFactory(dyn, 0)
	}
	if caps.GatewayAPI && c.dynFactory != nil {
		routes := c.dynFactory.ForResource(httpRoutesGVR)
		gateways := c.dynFactory.ForResource(gatewaysGVR)
		c.httpRoutes, c.gateways = routes.Lister(), gateways.Lister()
		shared = append(shared, routes.Informer(), gateways.Informer())
	}
	if caps.CertManager && c.dynFactory != nil {
		certs := c.dynFactory.ForResource(CertificatesGVR)
		c.certs = certs.Lister()
		shared = append(shared, certs.Informer())
	}
	c.caps.CertManager = c.certs != nil

	handler := cache.ResourceEventHandlerFuncs{
		AddFunc:    func(any) { c.notify() },
		UpdateFunc: func(any, any) { c.notify() },
		DeleteFunc: func(any) { c.notify() },
	}
	for _, inf := range shared {
		if _, err := inf.AddEventHandler(handler); err != nil {
			return nil, fmt.Errorf("add event handler: %w", err)
		}
	}
	return c, nil
}

// Start runs the informers until ctx is done and marks the cluster synced
// once every cache holds the initial list.
func (c *Cluster) Start(ctx context.Context) {
	c.factory.Start(ctx.Done())
	if c.dynFactory != nil {
		c.dynFactory.Start(ctx.Done())
	}
	if c.caps.Metrics {
		go c.pollMetrics(ctx)
	}
	if c.nodeStats != nil {
		go c.pollDisk(ctx)
	}

	go func() {
		start := time.Now()
		for typ, ok := range c.factory.WaitForCacheSync(ctx.Done()) {
			if !ok {
				c.log.Error("informer cache did not sync", "type", typ.String())
				return
			}
		}
		if c.dynFactory != nil {
			for gvr, ok := range c.dynFactory.WaitForCacheSync(ctx.Done()) {
				if !ok {
					c.log.Error("informer cache did not sync", "resource", gvr.String())
					return
				}
			}
		}
		c.synced.Store(true)
		c.log.Info("informer caches synced", "took", time.Since(start).Round(time.Millisecond))
		c.notify()
	}()
}

// Synced reports whether every informer cache holds the initial list.
func (c *Cluster) Synced() bool { return c.synced.Load() }

// Changes delivers a signal after any watched object changes.
func (c *Cluster) Changes() <-chan struct{} { return c.changes }

// Capabilities returns the optional APIs found at start-up.
func (c *Cluster) Capabilities() party.Capabilities { return c.caps }

// notify signals a change without ever blocking an informer: if a signal
// is already pending, the new one is dropped because it says the same.
func (c *Cluster) notify() {
	select {
	case c.changes <- struct{}{}:
	default:
	}
}

// Input reads the caches into the input of party.Build.
func (c *Cluster) Input(now time.Time, troubleAfter time.Duration) (party.Input, error) {
	in := party.Input{Now: now, TroubleAfter: troubleAfter, Capabilities: c.caps}
	all := labels.Everything()
	var err error

	if in.Namespaces, err = c.namespaces.List(all); err != nil {
		return in, err
	}
	if in.Nodes, err = c.nodes.List(all); err != nil {
		return in, err
	}
	if in.Pods, err = c.pods.List(all); err != nil {
		return in, err
	}
	if in.Services, err = c.services.List(all); err != nil {
		return in, err
	}

	deployments, err := c.deployments.List(all)
	if err != nil {
		return in, err
	}
	statefuls, err := c.statefuls.List(all)
	if err != nil {
		return in, err
	}
	daemons, err := c.daemons.List(all)
	if err != nil {
		return in, err
	}
	cronJobs, err := c.cronJobs.List(all)
	if err != nil {
		return in, err
	}
	in.Workloads = workloads(deployments, statefuls, daemons, cronJobs)

	replicaSets, err := c.replicaSets.List(all)
	if err != nil {
		return in, err
	}
	controllerRevisions, err := c.revisions.List(all)
	if err != nil {
		return in, err
	}
	in.Revisions = revisions(replicaSets, controllerRevisions)

	ingresses, err := c.ingresses.List(all)
	if err != nil {
		return in, err
	}
	in.Routes = ingressRoutes(ingresses)

	if in.Claims, err = c.claims.List(all); err != nil {
		return in, err
	}
	c.usageMu.RLock()
	if c.caps.Metrics {
		in.Usage, in.NodeUsage = c.usage, c.nodeUsage
		if in.Usage == nil {
			in.Usage = map[string]party.Usage{}
		}
	}
	in.NodeDisk = c.nodeDisk
	c.usageMu.RUnlock()

	events, err := c.events.List(all)
	if err != nil {
		return in, err
	}
	in.Events = convertEvents(events)

	if c.certs != nil {
		certs, err := c.certs.List(all)
		if err != nil {
			return in, err
		}
		in.Certificates = certificates(certs, c.log)
	}

	if c.httpRoutes != nil {
		routes, err := c.httpRoutes.List(all)
		if err != nil {
			return in, err
		}
		gateways, err := c.gateways.List(all)
		if err != nil {
			return in, err
		}
		in.Routes = append(in.Routes, httpRoutes(routes, gateways, c.log)...)
	}
	return in, nil
}

// stripManagedFields drops metadata.managedFields before an object enters
// the cache. The panel never reads them, and they are often the largest
// part of an object, so this saves a good share of memory.
func stripManagedFields(obj any) (any, error) {
	if m, err := meta.Accessor(obj); err == nil {
		m.SetManagedFields(nil)
	}
	return obj, nil
}
