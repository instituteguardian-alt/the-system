package db

import (
	"context"
	"os"
	"testing"
)

func TestNewPoolRejectsBadDSN(t *testing.T) {
	ctx := context.Background()
	_, err := NewPool(ctx, DefaultPoolConfig("::not-a-dsn::"))
	if err == nil {
		t.Fatal("expected error for bad DSN")
	}
}

func TestNewPoolConnectsAndPings(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := NewPool(ctx, DefaultPoolConfig(dsn))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	var one int
	if err := pool.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		t.Fatalf("query: %v one=%d", err, one)
	}
}
