package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/triage-worker/internal/consumer"
	"github.com/myapp/triage-worker/internal/db"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	retentionOnce := flag.Bool("retention-once", false, "run outbox/event retention once and exit")
	flag.Parse()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL required")
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := db.Run(ctx, pool, logger); err != nil {
		return err
	}

	if *retentionOnce {
		outbox := consumer.NewOutboxConsumer(pool, logger)
		n, err := outbox.Evict(ctx)
		if err != nil {
			return err
		}
		logger.Info("retention-once complete", "outbox_rows", n)
		// Also mark poison messages that exceeded max attempts
		tag, err := pool.Exec(ctx, `
			UPDATE outbox SET state = 'dead_letter', updated_at = now()
			 WHERE state = 'pending'
			   AND attempts >= 10
			   AND (next_attempt_at IS NULL OR next_attempt_at < now())`)
		if err != nil {
			logger.Warn("dead_letter promote", "err", err)
		} else {
			logger.Info("dead_letter promoted", "rows", tag.RowsAffected())
		}
		return nil
	}

	// Health endpoint with DB dependency check.
	healthAddr := os.Getenv("HEALTH_ADDR")
	if healthAddr == "" {
		healthAddr = ":8081"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		pingCtx, c := context.WithTimeout(r.Context(), 2*time.Second)
		defer c()
		if err := pool.Ping(pingCtx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"degraded"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	srv := &http.Server{Addr: healthAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("health server", "err", err)
		}
	}()
	defer func() {
		shutdownCtx, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		_ = srv.Shutdown(shutdownCtx)
	}()

	outbox := consumer.NewOutboxConsumer(pool, logger)
	telemetry := consumer.NewTelemetryConsumer(pool, logger)

	go outbox.Run(ctx)
	go telemetry.Run(ctx)

	<-ctx.Done()
	logger.Info("shutdown requested")
	return nil
}
