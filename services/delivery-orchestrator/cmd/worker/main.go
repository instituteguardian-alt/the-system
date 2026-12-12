package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/delivery-orchestrator/internal/c2"
	"github.com/myapp/delivery-orchestrator/internal/dispatch"
	"github.com/myapp/delivery-orchestrator/internal/planner"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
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
	// Migrations are owned by triage-worker / infra; do not run a missing db.Run.

	healthAddr := os.Getenv("HEALTH_ADDR")
	if healthAddr == "" {
		healthAddr = ":8082"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		pingCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(pingCtx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"degraded","db":"down"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","db":"ok"}`))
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

	disp := dispatch.New(pool)
	pl := planner.Planner{Pool: pool}
	sink := &c2.Sink{Pool: pool}

	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	aggTick := time.NewTicker(5 * time.Minute)
	defer aggTick.Stop()

	logger.Info("delivery orchestrator running", "health", healthAddr)

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
			if err := processPlannedIntents(ctx, pool, disp, pl, logger); err != nil {
				logger.Error("dispatch cycle", "err", err)
			}
		case <-aggTick.C:
			logger.Info("c2 aggregator tick")
			if err := aggregateAllTenants(ctx, pool, sink, logger); err != nil {
				logger.Warn("c2 aggregate", "err", err)
			}
		}
	}
}

// processPlannedIntents picks up intents in 'planned' or 'authorized' state
// and runs the dispatcher for each.
func processPlannedIntents(
	ctx context.Context,
	pool *pgxpool.Pool,
	disp *dispatch.Dispatcher,
	pl planner.Planner,
	logger *slog.Logger,
) error {
	rows, err := pool.Query(ctx, `
		SELECT intent_id, tenant_id, endpoint_id, actor_id
		  FROM delivery_intents
		 WHERE state IN ('planned', 'authorized')
		 ORDER BY created_at ASC
		 LIMIT 50
		 FOR UPDATE SKIP LOCKED`)
	if err != nil {
		// Table may not exist yet during bootstrap
		return err
	}
	defer rows.Close()

	type intent struct {
		id, tenant, endpoint, actor uuid.UUID
	}
	var list []intent
	for rows.Next() {
		var it intent
		if err := rows.Scan(&it.id, &it.tenant, &it.endpoint, &it.actor); err != nil {
			return err
		}
		list = append(list, it)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, it := range list {
		plan, err := pl.PlanFor(ctx, it.tenant, it.endpoint, it.actor)
		if err != nil {
			logger.Warn("plan failed", "intent", it.id, "err", err)
			_, _ = pool.Exec(ctx, `
				UPDATE delivery_intents SET state = 'failed', updated_at = now()
				 WHERE intent_id = $1`, it.id)
			continue
		}
		// Prefer the existing intent id over a newly generated one
		plan.IntentID = it.id

		_, _ = pool.Exec(ctx, `
			UPDATE delivery_intents SET state = 'dispatching', updated_at = now()
			 WHERE intent_id = $1`, it.id)

		var lastErr error
		success := false
		for _, v := range plan.Vectors {
			if err := disp.Dispatch(ctx, it.id, v); err != nil {
				lastErr = err
				continue
			}
			success = true
			break
		}
		if success {
			_, _ = pool.Exec(ctx, `
				UPDATE delivery_intents SET state = 'dispatched', updated_at = now()
				 WHERE intent_id = $1`, it.id)
			logger.Info("intent dispatched", "intent", it.id)
		} else {
			_, _ = pool.Exec(ctx, `
				UPDATE delivery_intents SET state = 'failed', updated_at = now()
				 WHERE intent_id = $1`, it.id)
			logger.Warn("intent dispatch failed", "intent", it.id, "err", lastErr)
		}
	}
	return nil
}


func aggregateAllTenants(ctx context.Context, pool *pgxpool.Pool, sink *c2.Sink, logger *slog.Logger) error {
	rows, err := pool.Query(ctx, `SELECT DISTINCT tenant_id FROM c2_feedback WHERE recorded_at > now() - interval '24 hours'`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var tid uuid.UUID
		if err := rows.Scan(&tid); err != nil {
			return err
		}
		aggs, err := sink.Aggregate(ctx, tid, 24)
		if err != nil {
			logger.Warn("aggregate tenant", "tenant", tid, "err", err)
			continue
		}
		logger.Info("c2 aggregate", "tenant", tid, "buckets", len(aggs))
	}
	return rows.Err()
}
