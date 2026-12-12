package processor

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/myapp/triage-worker/internal/db"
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
	if err := db.Run(context.Background(), pool, nil); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool
}

func TestNormalizerRejectsBadChannel(t *testing.T) {
	n := &Normalizer{}
	raw, _ := json.Marshal(map[string]any{
		"event_id": uuid.New(), "tenant_id": uuid.New(), "schema_version": 1, "channel": "bogus",
	})
	err := n.Process(context.Background(), nil, Input{TenantID: "x", Channel: "bogus", Payload: raw})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNormalizerAcceptsValid(t *testing.T) {
	n := &Normalizer{}
	tid := uuid.New().String()
	raw, _ := json.Marshal(map[string]any{
		"event_id": uuid.New(), "tenant_id": tid, "schema_version": 1, "channel": "session",
	})
	if err := n.Process(context.Background(), nil, Input{TenantID: tid, Channel: "session", Payload: raw}); err != nil {
		t.Fatalf("valid event rejected: %v", err)
	}
}

func TestSessionNormalizerRejectsUnknownSource(t *testing.T) {
	s := &SessionNormalizer{}
	raw, _ := json.Marshal(map[string]any{
		"source": "skype", "kind": "message", "content": "hi",
	})
	if err := s.Process(context.Background(), nil, Input{Channel: "session", Payload: raw}); err == nil {
		t.Fatal("expected unknown source rejection")
	}
}

func TestSensorNormalizerRejectsBadLatitude(t *testing.T) {
	s := &SensorNormalizer{}
	raw, _ := json.Marshal(map[string]any{
		"sensor": "gps", "latitude": 999.0, "longitude": 0.0,
	})
	if err := s.Process(context.Background(), nil, Input{Channel: "sensor", Payload: raw}); err == nil {
		t.Fatal("expected latitude rejection")
	}
}

func TestChainShortCircuitsOnError(t *testing.T) {
	c := NewChainWith(
		&Normalizer{},
		&SessionNormalizer{},
	)
	raw, _ := json.Marshal(map[string]any{
		"source": "skype", "kind": "message",
	})
	err := c.Process(context.Background(), nil, Input{
		TenantID: "x", Channel: "session", Payload: raw,
	})
	if err == nil {
		t.Fatal("expected chain failure")
	}
}
