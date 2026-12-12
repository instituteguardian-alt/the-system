package c2

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func poolOrSkip(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestRecordAndAggregate(t *testing.T) {
	pool := poolOrSkip(t)
	var tenant uuid.UUID
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO tenants (id, name,status) VALUES ($1, $2, 'active') RETURNING id`,
		uuid.New(), "c2-"+uuid.NewString()).Scan(&tenant); err != nil {
		t.Fatalf("tenant: %v", err)
	}
	s := &Sink{Pool: pool}
	ctx := context.Background()
	if err := s.Record(ctx, Feedback{
		TenantID: tenant, EndpointID: uuid.New(), IntentID: uuid.New(),
		Taxonomy: "rce_stage_failed", Stage: "rce", FailureCode: 3, FailureReason: "x",
	}); err != nil {
		t.Fatalf("record: %v", err)
	}
	if err := s.Record(ctx, Feedback{
		TenantID: tenant, EndpointID: uuid.New(), IntentID: uuid.New(),
		Taxonomy: "rce_stage_failed", Stage: "rce", FailureCode: 3, FailureReason: "y",
	}); err != nil {
		t.Fatalf("record2: %v", err)
	}
	agg, err := s.Aggregate(ctx, tenant, 1)
	if err != nil {
		t.Fatalf("aggregate: %v", err)
	}
	if len(agg) != 1 || agg[0].Taxonomy != "rce_stage_failed" || agg[0].Count != 2 {
		t.Fatalf("unexpected aggregate: %+v", agg)
	}
}
