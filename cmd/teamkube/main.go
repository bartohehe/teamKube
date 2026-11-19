// Command teamkube serves the teamKube panel: a JRPG-style party screen for a
// home Kubernetes cluster.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/klog/v2"
	metricsv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"
	metricsclient "k8s.io/metrics/pkg/client/clientset/versioned"

	"github.com/bartohehe/teamkube/internal/actions"
	"github.com/bartohehe/teamkube/internal/audit"
	"github.com/bartohehe/teamkube/internal/auth"
	"github.com/bartohehe/teamkube/internal/cluster"
	"github.com/bartohehe/teamkube/internal/config"
	"github.com/bartohehe/teamkube/internal/live"
	"github.com/bartohehe/teamkube/internal/party"
	"github.com/bartohehe/teamkube/internal/server"
	"github.com/bartohehe/teamkube/web"
)

// Snapshot rebuild timing: wait this long after a change for more changes,
// and rebuild at least this often for time-based state (trouble threshold).
const (
	rebuildDebounce = 300 * time.Millisecond
	rebuildInterval = 15 * time.Second
)

// version is set at build time: -ldflags "-X main.version=v1.2.3".
var version = "dev"

func main() {
	run := run
	if len(os.Args) > 1 && os.Args[1] == "hash-password" {
		run = hashPassword
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "teamkube:", err)
		os.Exit(1)
	}
}

// run holds the real main logic. Returning an error instead of calling
// os.Exit deep inside lets deferred cleanups run.
func run() error {
	cfg, err := config.FromEnv(os.Getenv)
	if err != nil {
		return err
	}
	authService, err := auth.New(cfg.PasswordHash, nil)
	if err != nil {
		return fmt.Errorf("%s: %w (a shell may have expanded the $ signs; quote the value with single quotes)", config.EnvPasswordHash, err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
	// client-go logs through klog; send it to the same structured logger.
	klog.SetSlogLogger(logger)
	logger.Info("starting teamkube", "version", version)

	restCfg, source, err := cluster.RESTConfig()
	if err != nil {
		return err
	}
	logger.Info("kubernetes api", "host", restCfg.Host, "config", source)

	client, err := kubernetes.NewForConfig(restCfg)
	if err != nil {
		return fmt.Errorf("kubernetes client: %w", err)
	}
	dyn, err := dynamic.NewForConfig(restCfg)
	if err != nil {
		return fmt.Errorf("dynamic client: %w", err)
	}

	// The context is canceled on Ctrl+C (os.Interrupt, also on Windows) and
	// on SIGTERM, which Kubernetes sends before it stops the pod.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	metrics, err := metricsclient.NewForConfig(restCfg)
	if err != nil {
		return fmt.Errorf("metrics client: %w", err)
	}
	opts := cluster.Options{
		Log:     logger,
		Client:  client,
		Dynamic: dyn,
		PodMetrics: func(ctx context.Context) (*metricsv1beta1.PodMetricsList, error) {
			return metrics.MetricsV1beta1().PodMetricses("").List(ctx, metav1.ListOptions{})
		},
		NodeMetrics: func(ctx context.Context) (*metricsv1beta1.NodeMetricsList, error) {
			return metrics.MetricsV1beta1().NodeMetricses().List(ctx, metav1.ListOptions{})
		},
		// The kubelet's summary through the API server proxy; needs get on
		// nodes/proxy. Works the same on Talos, which has no node SSH.
		NodeStats: func(ctx context.Context, node string) ([]byte, error) {
			return client.CoreV1().RESTClient().Get().
				AbsPath("/api/v1/nodes", node, "proxy", "stats", "summary").DoRaw(ctx)
		},
	}

	hub := live.NewHub()
	lazy := &lazyCluster{}
	auditLog := audit.New(logger)
	actionService := actions.New(client, dyn, lazy, auditLog, nil)
	// The cluster connects in the background: the HTTP server starts at
	// once, answers /healthz, and reports "syncing" until data arrives.
	go watchCluster(ctx, logger, opts, hub, lazy, auditLog, cfg.TroubleAfter)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(server.Options{Logger: logger, UI: web.Dist(), Snapshots: hub, Logs: lazy, Actions: actionService, Auth: authService}),
		ReadHeaderTimeout: 10 * time.Second,
		// No WriteTimeout on purpose: live updates and pod logs are
		// long-lived Server-Sent Events streams.
	}

	// ListenAndServe blocks, so it runs in its own goroutine and reports
	// its result through a buffered channel (buffered so the goroutine can
	// always finish, even if nobody reads the value).
	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", cfg.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Shutdown waits for open requests, but SSE streams never end on their
	// own. Their request contexts are canceled when the server closes the
	// connections after the timeout, which is fine for a shutdown.
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}

// watchCluster discovers the optional APIs (retrying until the API server
// answers), starts the informers and keeps the hub up to date.
func watchCluster(ctx context.Context, log *slog.Logger, opts cluster.Options, hub *live.Hub, lazy *lazyCluster, auditLog *audit.Log, troubleAfter time.Duration) {
	caps, err := discoverWithRetry(ctx, log, opts.Client)
	if err != nil {
		return // ctx canceled
	}
	log.Info("optional apis", "metrics", caps.Metrics, "gatewayApi", caps.GatewayAPI, "certManager", caps.CertManager)

	opts.Capabilities = caps
	c, err := cluster.New(opts)
	if err != nil {
		log.Error("cluster setup", "err", err)
		return
	}
	c.Start(ctx)
	lazy.cluster.Store(c)

	build := func() ([]byte, error) {
		if !c.Synced() {
			return nil, nil
		}
		in, err := c.Input(time.Now(), troubleAfter)
		if err != nil {
			return nil, err
		}
		in.Audit = auditLog.Entries()
		return json.Marshal(party.Build(in))
	}
	live.Run(ctx, log, hub, merge(ctx, c.Changes(), auditLog.Changes()), build, rebuildDebounce, rebuildInterval)
}

// merge forwards signals from several channels into one, so a rebuild
// follows cluster changes and new audit entries alike.
func merge(ctx context.Context, sources ...<-chan struct{}) <-chan struct{} {
	out := make(chan struct{}, 1)
	for _, src := range sources {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case <-src:
					select {
					case out <- struct{}{}:
					default: // a signal is already pending
					}
				}
			}
		}()
	}
	return out
}

// discoverWithRetry calls cluster.Discover with exponential backoff, from
// one second up to 30 seconds between attempts.
func discoverWithRetry(ctx context.Context, log *slog.Logger, client kubernetes.Interface) (party.Capabilities, error) {
	wait := time.Second
	for {
		caps, err := cluster.Discover(client.Discovery())
		if err == nil {
			return caps, nil
		}
		log.Warn("kubernetes api not reachable, retrying", "err", err, "in", wait)
		select {
		case <-ctx.Done():
			return caps, ctx.Err()
		case <-time.After(wait):
		}
		wait = min(wait*2, 30*time.Second)
	}
}

// lazyCluster gives the HTTP handlers access to the cluster once it exists.
// The HTTP server starts before discovery finishes, so it cannot get the
// *cluster.Cluster up front. atomic.Pointer makes the hand-over safe
// between goroutines. Until the caches have synced, every call reports
// "not ready" instead of answering from an incomplete cache.
type lazyCluster struct {
	cluster atomic.Pointer[cluster.Cluster]
}

func (l *lazyCluster) ready() (*cluster.Cluster, bool) {
	c := l.cluster.Load()
	return c, c != nil && c.Synced()
}

// PodLogs implements server.LogSource.
func (l *lazyCluster) PodLogs(ctx context.Context, namespace, name, container string, previous bool) (io.ReadCloser, error) {
	c, ok := l.ready()
	if !ok {
		return nil, server.ErrNotReady
	}
	return c.PodLogs(ctx, namespace, name, container, previous)
}

// Pod implements actions.Cache.
func (l *lazyCluster) Pod(namespace, name string) (*corev1.Pod, error) {
	c, ok := l.ready()
	if !ok {
		return nil, actions.ErrNotReady
	}
	return c.Pod(namespace, name)
}

// Workloads implements actions.Cache.
func (l *lazyCluster) Workloads(namespace, key string) ([]party.Workload, error) {
	c, ok := l.ready()
	if !ok {
		return nil, actions.ErrNotReady
	}
	return c.Workloads(namespace, key)
}

// Certificate implements actions.Cache.
func (l *lazyCluster) Certificate(namespace, name string) (*unstructured.Unstructured, error) {
	c, ok := l.ready()
	if !ok {
		return nil, actions.ErrNotReady
	}
	return c.Certificate(namespace, name)
}
