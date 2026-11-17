// Command teamkube serves the teamKube panel: a JRPG-style party screen for a
// home Kubernetes cluster.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bartohehe/teamkube/internal/config"
	"github.com/bartohehe/teamkube/internal/server"
	"github.com/bartohehe/teamkube/web"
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

	// The context is canceled on Ctrl+C (os.Interrupt, also on Windows) and
	// on SIGTERM, which Kubernetes sends before it stops the pod.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.New(logger, web.Dist()),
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
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
