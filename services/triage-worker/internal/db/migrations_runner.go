package db

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

const advisoryLockKey int64 = 0x4D59_4150_504D_4947

type Migration struct {
	Version  int64
	Name     string
	Checksum string
	SQL      string
}

var ErrDirtyState = errors.New("dirty migration state: applied migration checksum mismatch")

func LoadMigrations() ([]Migration, error) {
	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("read embedded migrations: %w", err)
	}
	type raw struct {
		name string
		data []byte
	}
	var raws []raw
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		data, err := migrationFS.ReadFile("migrations/" + e.Name())
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", e.Name(), err)
		}
		if len(strings.TrimSpace(string(data))) == 0 {
			return nil, fmt.Errorf("migration %s is empty", e.Name())
		}
		raws = append(raws, raw{name: e.Name(), data: data})
	}
	migrations := make([]Migration, 0, len(raws))
	seen := make(map[int64]string, len(raws))
	for _, r := range raws {
		version, err := parseVersion(r.name)
		if err != nil {
			return nil, err
		}
		if prev, dup := seen[version]; dup {
			return nil, fmt.Errorf("duplicate migration version %d: %s and %s", version, prev, r.name)
		}
		seen[version] = r.name
		sum := sha256.Sum256(r.data)
		migrations = append(migrations, Migration{
			Version:  version,
			Name:     strings.TrimSuffix(r.name, ".sql"),
			Checksum: hex.EncodeToString(sum[:]),
			SQL:      string(r.data),
		})
	}
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})
	for i := 1; i < len(migrations); i++ {
		if migrations[i].Version <= migrations[i-1].Version {
			return nil, fmt.Errorf("migrations not strictly increasing: %d then %d",
				migrations[i-1].Version, migrations[i].Version)
		}
	}
	if len(migrations) == 0 {
		return nil, errors.New("no migrations found")
	}
	return migrations, nil
}

func parseVersion(filename string) (int64, error) {
	base := strings.TrimSuffix(filename, ".sql")
	idx := strings.IndexByte(base, '_')
	if idx <= 0 {
		return 0, fmt.Errorf("migration %q missing NNN_ prefix", filename)
	}
	numPart := base[:idx]
	for _, c := range numPart {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("migration %q prefix %q is not numeric", filename, numPart)
		}
	}
	v, err := strconv.ParseInt(numPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("migration %q prefix parse: %w", filename, err)
	}
	if v <= 0 {
		return 0, fmt.Errorf("migration %q version must be > 0", filename)
	}
	return v, nil
}

type appliedRow struct {
	Version  int64
	Name     string
	Checksum string
}

func Run(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger) error {
	if logger == nil {
		logger = slog.Default()
	}
	migrations, err := LoadMigrations()
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire conn: %w", err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", advisoryLockKey); err != nil {
		return fmt.Errorf("acquire advisory lock: %w", err)
	}
	defer func() {
		_, _ = conn.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock($1)", advisoryLockKey)
	}()

	applied, err := readApplied(ctx, conn)
	if err != nil {
		return err
	}
	if err := checkChecksums(migrations, applied); err != nil {
		return err
	}
	appliedSet := make(map[int64]appliedRow, len(applied))
	for _, a := range applied {
		appliedSet[a.Version] = a
	}
	appliedCount := 0
	for _, m := range migrations {
		if _, done := appliedSet[m.Version]; done {
			continue
		}
		if err := applyOne(ctx, conn, m, logger); err != nil {
			return fmt.Errorf("apply %s: %w", m.Name, err)
		}
		appliedCount++
	}
	logger.Info("migrations complete",
		"applied", appliedCount,
		"total", len(migrations),
		"latest", migrations[len(migrations)-1].Version)
	return nil
}

func readApplied(ctx context.Context, conn *pgxpool.Conn) ([]appliedRow, error) {
	var exists bool
	if err := conn.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name = 'schema_versions'
		)`).Scan(&exists); err != nil {
		return nil, fmt.Errorf("check schema_versions existence: %w", err)
	}
	if !exists {
		return nil, nil
	}
	rows, err := conn.Query(ctx, `SELECT version, name, checksum FROM schema_versions ORDER BY version`)
	if err != nil {
		return nil, fmt.Errorf("read schema_versions: %w", err)
	}
	defer rows.Close()
	var out []appliedRow
	for rows.Next() {
		var r appliedRow
		if err := rows.Scan(&r.Version, &r.Name, &r.Checksum); err != nil {
			return nil, fmt.Errorf("scan schema_versions: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate schema_versions: %w", err)
	}
	return out, nil
}

func checkChecksums(migrations []Migration, applied []appliedRow) error {
	embedded := make(map[int64]Migration, len(migrations))
	for _, m := range migrations {
		embedded[m.Version] = m
	}
	for _, a := range applied {
		m, ok := embedded[a.Version]
		if !ok {
			return fmt.Errorf("%w: applied version %d (%s) has no embedded file",
				ErrDirtyState, a.Version, a.Name)
		}
		if m.Checksum != a.Checksum {
			return fmt.Errorf("%w: version %d expected checksum %s got %s",
				ErrDirtyState, a.Version, a.Checksum, m.Checksum)
		}
	}
	return nil
}

func applyOne(ctx context.Context, conn *pgxpool.Conn, m Migration, logger *slog.Logger) error {
	start := time.Now()
	selfWrapped := hasTopLevelBeginCommit(m.SQL)
	if selfWrapped {
		if _, err := conn.Exec(ctx, m.SQL); err != nil {
			return fmt.Errorf("exec (self-wrapped): %w", err)
		}
	} else {
		tx, err := conn.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			return fmt.Errorf("begin tx: %w", err)
		}
		if _, err := tx.Exec(ctx, m.SQL); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("exec: %w", err)
		}
		if err := recordVersion(ctx, tx, m, time.Since(start)); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit: %w", err)
		}
		logger.Info("migration applied", "version", m.Version, "name", m.Name,
			"ms", time.Since(start).Milliseconds())
		return nil
	}
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin version tx: %w", err)
	}
	if err := recordVersion(ctx, tx, m, time.Since(start)); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit version: %w", err)
	}
	logger.Info("migration applied", "version", m.Version, "name", m.Name,
		"ms", time.Since(start).Milliseconds())
	return nil
}

func recordVersion(ctx context.Context, tx pgx.Tx, m Migration, elapsed time.Duration) error {
	ms := elapsed.Milliseconds()
	if ms < 0 {
		ms = 0
	}
	if ms > 2_147_483_647 {
		ms = 2_147_483_647
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO schema_versions (version, name, checksum, execution_ms)
		VALUES ($1, $2, $3, $4)`, m.Version, m.Name, m.Checksum, int32(ms))
	if err != nil {
		return fmt.Errorf("record version %d: %w", m.Version, err)
	}
	return nil
}

func hasTopLevelBeginCommit(sql string) bool {
	upper := strings.ToUpper(sql)
	return strings.Contains(upper, "\nBEGIN;") || strings.HasPrefix(strings.TrimSpace(upper), "BEGIN;")
}
