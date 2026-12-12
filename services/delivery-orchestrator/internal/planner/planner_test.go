package planner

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

func seedTenant(t *testing.T, pool *pgxpool.Pool) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO tenants (id, name, status) VALUES ($1, $2, 'active') RETURNING id`,
		uuid.New(), "dp-"+uuid.NewString()).Scan(&id); err != nil {
		t.Fatalf("tenant: %v", err)
	}
	return id
}

func seedEndpoint(t *testing.T, pool *pgxpool.Pool, tenant uuid.UUID, status string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO endpoints (id, tenant_id, status, epoch, policy_version, last_client_seq,
					       device_model, os_version, public_key_b64, enrolled_at)
				VALUES ($1,$2,$3,1,0,0,'T','1','x',now()) RETURNING id`,
				uuid.New(), tenant, status).Scan(&id); err != nil {
		t.Fatalf("endpoint: %v", err)
	}
	return id
}

func seedPolicy(t *testing.T, pool *pgxpool.Pool, tenant uuid.UUID, actions bool) {
	t.Helper()
	body := []byte(`{"actions_enabled":` + map[bool]string{true: "true", false: "false"}[actions] + `}`)
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO policies (id, tenant_id, version, body, signature_b64, issued_by)
				VALUES ($1,$2,1,$3,'sig',$4)`,
				uuid.New(), tenant, body, uuid.New()); err != nil {
		t.Fatalf("policy: %v", err)
	}
}

func TestPlanForRequiresPolicy(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant, "active")
	p := &Planner{Pool: pool}
	_, err := p.PlanFor(context.Background(), tenant, endpoint, uuid.New())
	if err == nil || err.Error() != "no policy" {
		t.Fatalf("want no policy, got %v", err)
	}
}

func TestPlanForRequiresActionsEnabled(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant, "active")
	seedPolicy(t, pool, tenant, false)
	p := &Planner{Pool: pool}
	_, err := p.PlanFor(context.Background(), tenant, endpoint, uuid.New())
	if err == nil || err.Error() != "delivery not enabled by policy" {
		t.Fatalf("want disabled, got %v", err)
	}
}

func TestPlanForRejectsSuspendedEndpoint(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant, "suspended")
	seedPolicy(t, pool, tenant, true)
	p := &Planner{Pool: pool}
	_, err := p.PlanFor(context.Background(), tenant, endpoint, uuid.New())
	if err == nil {
		t.Fatal("expected suspended rejection")
	}
}

func TestPlanForHappyPath(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant, "active")
	seedPolicy(t, pool, tenant, true)
	p := &Planner{Pool: pool}
	plan, err := p.PlanFor(context.Background(), tenant, endpoint, uuid.New())
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if len(plan.Vectors) == 0 {
		t.Fatal("expected at least one vector")
	}
	if plan.Vectors[0].Kind != "http" {
		t.Fatalf("expected http first, got %s", plan.Vectors[0].Kind)
	}
}

func TestNextVectorSkipsAttempted(t *testing.T) {
	pool := poolOrSkip(t)
	tenant := seedTenant(t, pool)
	endpoint := seedEndpoint(t, pool, tenant, "active")
	seedPolicy(t, pool, tenant, true)
	p := &Planner{Pool: pool}
	plan, err := p.PlanFor(context.Background(), tenant, endpoint, uuid.New())
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if err := p.RecordAttempt(context.Background(), plan.IntentID, plan.Vectors[0], "failed", "x"); err != nil {
		t.Fatalf("record: %v", err)
	}
	v, ok, err := p.NextVector(context.Background(), plan)
	if err != nil || !ok {
		t.Fatalf("next: %v %v", err, ok)
	}
	if v.Kind == "http" {
		t.Fatal("http already attempted, should be skipped")
	}
}
