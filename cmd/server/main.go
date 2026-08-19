package main

import (
	"context"
	"corridorops/internal/application"
	"corridorops/internal/config"
	"corridorops/internal/httpapi"
	"corridorops/internal/platform/clock"
	"corridorops/internal/platform/identity"
	"corridorops/internal/store"
	"corridorops/internal/worker"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		slog.Error("corridorops stopped", "error", err)
		os.Exit(1)
	}
}
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	db, err := store.Open(ctx, cfg.DatabaseDSN)
	if err != nil {
		return err
	}
	defer db.Close()
	ids := &identity.Sequence{}
	now := clock.System{}.Now()
	if err := application.Bootstrap(ctx, db, ids, cfg.DefaultTenant, now); err != nil {
		return err
	}
	coordinator := application.NewCoordinator(db, clock.System{}, ids)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	api := httpapi.New(coordinator, logger)
	server := &http.Server{Addr: cfg.Address, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	outboxWorker := worker.NewOutboxWorker(db, worker.LogPublisher{}, cfg.WorkerInterval, cfg.WorkerBatchSize)
	alarmWorker := worker.NewAlarmWorker(db, worker.LogAlarmNotifier{}, cfg.WorkerInterval, cfg.WorkerBatchSize)
	go outboxWorker.Run(ctx)
	go alarmWorker.Run(ctx)
	serveErr := make(chan error, 1)
	go func() {
		logger.Info("corridorops listening", "address", cfg.Address)
		serveErr <- server.ListenAndServe()
	}()
	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
	}
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	return waitForWorkers(shutdownCtx, outboxWorker, alarmWorker)
}

type boundedWorker interface {
	WaitContext(context.Context) error
}

func waitForWorkers(ctx context.Context, workers ...boundedWorker) error {
	for _, current := range workers {
		if err := current.WaitContext(ctx); err != nil {
			return err
		}
	}
	return nil
}
