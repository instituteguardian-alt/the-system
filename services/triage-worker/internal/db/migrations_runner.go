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

const schemaVersionsBootstrapSQL = `
CREATE TABLE IF NOT EXISTS schema_versions (
    version        BIGINT       PRIMARY KEY,
    name           TEXT         NOT NULL,
    checksum       TEXT         NOT NULL,
    applied_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    applied_by     TEXT         NOT NULL DEFAULT current_user,
    execution_ms   INTEGER      NOT NULL,
    CONSTRAINT schema_versions_version_positive CHECK (version > 0),
    CONSTRAINT schema_versions_checksum_sha256 CHECK (checksum ~ '^[0-9a-f]{64}$')
);

CREATE INDEX IF NOT EXISTS schema_versions_applied_at_idx
    ON schema_versions (applied_at DESC);

CREATE OR REPLACE FUNCTION schema_versions_enforce_monotonic() RETURNS trigger AS $$
DECLARE
    max_version BIGINT;
BEGIN
    SELECT COALESCE(MAX(version), 0) INTO max_version FROM schema_versions;
    IF NEW.version <= max_version AND NOT EXISTS (
        SELECT 1 FROM schema_versions WHERE version = NEW.version
    ) THEN
        RAISE EXCEPTION 'migration version % is not greater than current max %',
            NEW.version, max_version;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS schema_versions_monotonic_trg ON schema_versions;
CREATE TRIGGER schema_versions_monotonic_trg
    BEFORE INSERT ON schema_versions
    FOR EACH ROW EXECUTE FUNCTION schema_versions_enforce_monotonic();

CREATE OR REPLACE VIEW schema_versions_current AS
SELECT
    COALESCE(MAX(version), 0) AS current_version,
    COUNT(*)                  AS applied_count,
    MAX(applied_at)           AS last_applied_at
FROM schema_versions;
`

type Migration struct {
	Version  int64
	Name     string
	Checksum string
	SQL      string
}

var ErrDirtyState = errors.New(
	"dirty migration state: applied migration checksum mismatch",
)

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

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		data, err := migrationFS.ReadFile(
			"migrations/" + entry.Name(),
		)
		if err != nil {
			return nil, fmt.Errorf(
				"read migration %s: %w",
				entry.Name(),
				err,
			)
		}

		if len(strings.TrimSpace(string(data))) == 0 {
			return nil, fmt.Errorf(
				"migration %s is empty",
				entry.Name(),
			)
		}

		raws = append(raws, raw{
			name: entry.Name(),
			data: data,
		})
	}

	migrations := make([]Migration, 0, len(raws))
	seen := make(map[int64]string, len(raws))

	for _, item := range raws {
		version, err := parseVersion(item.name)
		if err != nil {
			return nil, err
		}

		if previous, duplicate := seen[version]; duplicate {
			return nil, fmt.Errorf(
				"duplicate migration version %d: %s and %s",
				version,
				previous,
				item.name,
			)
		}

		seen[version] = item.name

		sum := sha256.Sum256(item.data)

		migrations = append(migrations, Migration{
			Version:  version,
			Name:     strings.TrimSuffix(item.name, ".sql"),
			Checksum: hex.EncodeToString(sum[:]),
			SQL:      string(item.data),
		})
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	for i := 1; i < len(migrations); i++ {
		if migrations[i].Version <= migrations[i-1].Version {
			return nil, fmt.Errorf(
				"migrations not strictly increasing: %d then %d",
				migrations[i-1].Version,
				migrations[i].Version,
			)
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
		return 0, fmt.Errorf(
			"migration %q missing NNN_ prefix",
			filename,
		)
	}

	numPart := base[:idx]

	for _, c := range numPart {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf(
				"migration %q prefix %q is not numeric",
				filename,
				numPart,
			)
		}
	}

	version, err := strconv.ParseInt(numPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf(
			"migration %q prefix parse: %w",
			filename,
			err,
		)
	}

	if version <= 0 {
		return 0, fmt.Errorf(
			"migration %q version must be > 0",
			filename,
		)
	}

	return version, nil
}

type appliedRow struct {
	Version  int64
	Name     string
	Checksum string
}

func Run(
	ctx context.Context,
	pool *pgxpool.Pool,
	logger *slog.Logger,
) error {
	if pool == nil {
		return errors.New("migration pool is nil")
	}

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

	if _, err := conn.Exec(
		ctx,
		"SELECT pg_advisory_lock($1)",
		advisoryLockKey,
	); err != nil {
		return fmt.Errorf("acquire advisory lock: %w", err)
	}

	defer func() {
		_, _ = conn.Exec(
			context.WithoutCancel(ctx),
			"SELECT pg_advisory_unlock($1)",
			advisoryLockKey,
		)
	}()

	// Bootstrap the migration ledger before any migration is executed.
	// This allows migration 001 and all subsequent migrations to record
	// their versions without depending on migration 005 running first.
	if _, err := conn.Exec(ctx, schemaVersionsBootstrapSQL); err != nil {
		return fmt.Errorf(
			"bootstrap schema_versions: %w",
			err,
		)
	}

	applied, err := readApplied(ctx, conn)
	if err != nil {
		return err
	}

	if err := checkChecksums(migrations, applied); err != nil {
		return err
	}

	appliedSet := make(map[int64]appliedRow, len(applied))
	for _, migration := range applied {
		appliedSet[migration.Version] = migration
	}

	appliedCount := 0

	for _, migration := range migrations {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf(
				"migration execution canceled before version %d: %w",
				migration.Version,
				err,
			)
		}

		if _, done := appliedSet[migration.Version]; done {
			continue
		}

		if err := applyOne(
			ctx,
			conn,
			migration,
			logger,
		); err != nil {
			return fmt.Errorf(
				"apply %s: %w",
				migration.Name,
				err,
			)
		}

		appliedCount++

		appliedSet[migration.Version] = appliedRow{
			Version:  migration.Version,
			Name:     migration.Name,
			Checksum: migration.Checksum,
		}
	}

	logger.Info(
		"migrations complete",
		"applied", appliedCount,
		"total", len(migrations),
		"latest", migrations[len(migrations)-1].Version,
	)

	return nil
}

func readApplied(
	ctx context.Context,
	conn *pgxpool.Conn,
) ([]appliedRow, error) {
	var exists bool

	if err := conn.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM information_schema.tables
			WHERE table_schema = 'public'
			  AND table_name = 'schema_versions'
		)
	`).Scan(&exists); err != nil {
		return nil, fmt.Errorf(
			"check schema_versions existence: %w",
			err,
		)
	}

	if !exists {
		return nil, nil
	}

	rows, err := conn.Query(
		ctx,
		`SELECT version, name, checksum
		 FROM schema_versions
		 ORDER BY version`,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"read schema_versions: %w",
			err,
		)
	}
	defer rows.Close()

	var applied []appliedRow

	for rows.Next() {
		var row appliedRow

		if err := rows.Scan(
			&row.Version,
			&row.Name,
			&row.Checksum,
		); err != nil {
			return nil, fmt.Errorf(
				"scan schema_versions: %w",
				err,
			)
		}

		applied = append(applied, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate schema_versions: %w",
			err,
		)
	}

	return applied, nil
}

func checkChecksums(
	migrations []Migration,
	applied []appliedRow,
) error {
	embedded := make(map[int64]Migration, len(migrations))

	for _, migration := range migrations {
		embedded[migration.Version] = migration
	}

	for _, row := range applied {
		migration, exists := embedded[row.Version]

		if !exists {
			return fmt.Errorf(
				"%w: applied version %d (%s) has no embedded file",
				ErrDirtyState,
				row.Version,
				row.Name,
			)
		}

		if migration.Checksum != row.Checksum {
			return fmt.Errorf(
				"%w: version %d expected checksum %s got %s",
				ErrDirtyState,
				row.Version,
				row.Checksum,
				migration.Checksum,
			)
		}
	}

	return nil
}

func applyOne(
	ctx context.Context,
	conn *pgxpool.Conn,
	migration Migration,
	logger *slog.Logger,
) error {
	start := time.Now()

	selfWrapped := hasTopLevelBeginCommit(migration.SQL)

	if selfWrapped {
		// Preserve support for migrations that manage their own transaction.
		// The SQL execution and ledger recording cannot be one atomic
		// transaction in this case.
		if _, err := conn.Exec(ctx, migration.SQL); err != nil {
			return fmt.Errorf(
				"exec (self-wrapped): %w",
				err,
			)
		}

		tx, err := conn.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			return fmt.Errorf(
				"begin version tx: %w",
				err,
			)
		}

		if err := recordVersion(
			ctx,
			tx,
			migration,
			time.Since(start),
		); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf(
				"commit version: %w",
				err,
			)
		}

		logger.Info(
			"migration applied",
			"version", migration.Version,
			"name", migration.Name,
			"ms", time.Since(start).Milliseconds(),
		)

		return nil
	}

	tx, err := conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	if _, err := tx.Exec(ctx, migration.SQL); err != nil {
		_ = tx.Rollback(ctx)

		return fmt.Errorf(
			"exec: %w",
			err,
		)
	}

	if err := recordVersion(
		ctx,
		tx,
		migration,
		time.Since(start),
	); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf(
			"commit: %w",
			err,
		)
	}

	logger.Info(
		"migration applied",
		"version", migration.Version,
		"name", migration.Name,
		"ms", time.Since(start).Milliseconds(),
	)

	return nil
}

func recordVersion(
	ctx context.Context,
	tx pgx.Tx,
	migration Migration,
	elapsed time.Duration,
) error {
	ms := elapsed.Milliseconds()

	if ms < 0 {
		ms = 0
	}

	if ms > 2_147_483_647 {
		ms = 2_147_483_647
	}

	_, err := tx.Exec(
		ctx,
		`INSERT INTO schema_versions
			(version, name, checksum, execution_ms)
		 VALUES ($1, $2, $3, $4)`,
		migration.Version,
		migration.Name,
		migration.Checksum,
		int32(ms),
	)

	if err != nil {
		return fmt.Errorf(
			"record version %d: %w",
			migration.Version,
			err,
		)
	}

	return nil
}

func hasTopLevelBeginCommit(sql string) bool {
	upper := strings.ToUpper(sql)

	return strings.Contains(upper, "\nBEGIN;") ||
		strings.HasPrefix(strings.TrimSpace(upper), "BEGIN;")
}
