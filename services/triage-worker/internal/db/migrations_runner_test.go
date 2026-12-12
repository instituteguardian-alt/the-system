package db

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestParseVersion(t *testing.T) {
	cases := []struct {
		in      string
		want    int64
		wantErr bool
	}{
		{"001_init_core_tables.sql", 1, false},
		{"013_actions.sql", 13, false},
		{"000_zero.sql", 0, true},
		{"abc_bad.sql", 0, true},
		{"nounderscore.sql", 0, true},
		{"-1_neg.sql", 0, true},
		{"01x_bad.sql", 0, true},
	}
	for _, c := range cases {
		got, err := parseVersion(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("parseVersion(%q): expected error, got %d", c.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseVersion(%q): unexpected error: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("parseVersion(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestLoadMigrationsStrictlyIncreasing(t *testing.T) {
	ms, err := LoadMigrations()
	if err != nil {
		t.Fatalf("LoadMigrations: %v", err)
	}
	if len(ms) == 0 {
		t.Fatal("expected at least one migration")
	}
	for i := 1; i < len(ms); i++ {
		if ms[i].Version <= ms[i-1].Version {
			t.Fatalf("not strictly increasing")
		}
	}
}

func TestRunIdempotent(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	if err := Run(ctx, pool, nil); err != nil {
		t.Fatalf("first Run: %v", err)
	}
	if err := Run(ctx, pool, nil); err != nil {
		t.Fatalf("second Run: %v", err)
	}
}

func TestChecksumMismatchRefused(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	if err := Run(ctx, pool, nil); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	defer conn.Release()
	var version int64
	if err := conn.QueryRow(ctx,
		`SELECT version FROM schema_versions ORDER BY version LIMIT 1`).Scan(&version); err != nil {
		t.Fatalf("pick version: %v", err)
	}
	if _, err := conn.Exec(ctx,
		`UPDATE schema_versions SET checksum = repeat('0',64) WHERE version = $1`, version); err != nil {
		t.Fatalf("corrupt checksum: %v", err)
	}
	t.Cleanup(func() {
		ms, _ := LoadMigrations()
		for _, m := range ms {
			if m.Version == version {
				_, _ = pool.Exec(context.Background(),
					`UPDATE schema_versions SET checksum = $1 WHERE version = $2`, m.Checksum, version)
			}
		}
	})
	err = Run(ctx, pool, nil)
	if err == nil || !strings.Contains(err.Error(), "dirty migration state") {
		t.Fatalf("expected dirty-state error, got: %v", err)
	}
}
