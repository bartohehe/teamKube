// Command teamkube serves the teamKube panel: a JRPG-style party screen for a
// home Kubernetes cluster.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/klog/v2"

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

func main() {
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

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
	// client-go logs through klog; send it to the same structured logger.
	klog.SetSlogLogger(logger)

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

	hub := live.NewHub()
	// The cluster connects in the background: the HTTP server starts at
	// once, answers /healthz, and reports "syncing" until data arrives.
	go watchCluster(ctx, logger, client, dyn, hub, cfg.TroubleAfter)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(server.Options{Logger: logger, UI: web.Dist(), Snapshots: hub}),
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
func watchCluster(ctx context.Context, log *slog.Logger, client kubernetes.Interface, dyn dynamic.Interface, hub *live.Hub, troubleAfter time.Duration) {
	caps, err := discoverWithRetry(ctx, log, client)
	if err != nil {
		return // ctx canceled
	}
	log.Info("optional apis", "metrics", caps.Metrics, "gatewayApi", caps.GatewayAPI, "certManager", caps.CertManager)

	c, err := cluster.New(log, client, dyn, caps)
	if err != nil {
		log.Error("cluster setup", "err", err)
		return
	}
	c.Start(ctx)

	build := func() ([]byte, error) {
		if !c.Synced() {
			return nil, nil
		}
		in, err := c.Input(time.Now(), troubleAfter)
		if err != nil {
			return nil, err
		}
		return json.Marshal(party.Build(in))
	}
	live.Run(ctx, log, hub, c.Changes(), build, rebuildDebounce, rebuildInterval)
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
