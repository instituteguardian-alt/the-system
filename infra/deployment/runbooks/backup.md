# Runbook: Backup

## Schedule
- Base backup: daily at 02:00 UTC.
- WAL archive: continuous (every 60s or 16MB).
- Retention: 30 days of base, 7 days of WAL.

## Verification
Weekly: restore the latest backup to a scratch DB and run
`SELECT current_version FROM schema_versions_current;` plus
`GET /v1/audit/verify`. Record result.

## Storage
- Base and WAL in object store (per-tenant key for encryption at rest).
- Cross-region replica for disaster recovery.

## Failure modes
- Backup job failure: page on-call, run manual `pg_basebackup`.
- WAL gap: immediately check `pg_stat_archiver`; if gap > 1h, treat as SEV1.


.github/workflows/schema-compat.yml

yaml
name: schema-compat

on:
  pull_request:
    paths:
      - "packages/shared-schemas/**"
      - ".github/workflows/schema-compat.yml"
  push:
    branches: [main]
    paths:
      - "packages/shared-schemas/**"

concurrency:
  group: schema-compat-${{ github.ref }}
  cancel-in-progress: true

jobs:
  validate:
    name: validate-schemas
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: "20"
          cache: "npm"
          cache-dependency-path: packages/shared-schemas/package-lock.json

      - name: Install
        working-directory: packages/shared-schemas
        run: npm ci

      - name: Validate schemas
        working-directory: packages/shared-schemas
        run: npm run validate

      - name: Check codegen is up to date
        working-directory: packages/shared-schemas
        run: |
          set -euo pipefail
          npm run codegen
          if ! git diff --quiet -- generated; then
            echo "::error::generated/ is out of date; run npm run codegen and commit"
            git --no-pager diff --stat -- generated
            exit 1
          fi

      - name: Lint TypeScript
        working-directory: packages/shared-schemas
        run: npm run lint

  required-fields-monotonic:
    name: required-fields-monotonic
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - name: Compare required-field snapshot
        run: |
          set -euo pipefail
          SNAPSHOT="packages/shared-schemas/required-snapshot.json"
          if [ ! -f "$SNAPSHOT" ]; then
            echo "::error::missing $SNAPSHOT"
            exit 1
          fi
          if git diff --name-only origin/main -- "$SNAPSHOT" | grep -q .; then
            echo "::warning::required-snapshot.json changed; reviewers must confirm removals are intentional"
          fi
.github/workflows/migration-check.yml

yaml
name: migration-check

on:
  pull_request:
    paths:
      - "services/ingestion-api/internal/db/migrations/**"
      - "services/triage-worker/internal/db/migrations/**"
      - "infra/migrations/**"
      - ".github/workflows/migration-check.yml"
  push:
    branches: [main]
    paths:
      - "services/ingestion-api/internal/db/migrations/**"
      - "services/triage-worker/internal/db/migrations/**"

concurrency:
  group: migration-check-${{ github.ref }}
  cancel-in-progress: true

jobs:
  mirror-drift:
    name: infra-mirror-in-sync
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.23"
          cache-dependency-path: services/ingestion-api/go.sum
      - name: Mirror drift (ingestion-api)
        working-directory: services/ingestion-api
        run: go run ./internal/tools/mirror_migrations.go -check
      - name: Mirror drift (triage-worker)
        working-directory: services/triage-worker
        run: |
          set -euo pipefail
          for f in internal/db/migrations/*.sql; do
            base=$(basename "$f")
            if ! cmp -s "$f" "../../infra/migrations/$base"; then
              echo "::error::triage-worker/$base differs from infra/migrations/$base"
              exit 1
            fi
          done

  apply-ingestion:
    name: apply-ingestion-api
    runs-on: ubuntu-latest
    needs: mirror-drift
    services:
      postgres:
        image: postgres:16
        env:
          POSTGRES_USER: mig
          POSTGRES_PASSWORD: mig
          POSTGRES_DB: migtest
        ports:
          - 5432:5432
        options: >-
          --health-cmd "pg_isready -U mig -d migtest"
          --health-interval 5s
          --health-timeout 5s
          --health-retries 10
    env:
      TEST_DATABASE_URL: postgres://mig:mig@localhost:5432/migtest?sslmode=disable
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.23"
          cache-dependency-path: services/ingestion-api/go.sum

      - name: Lint migrations
        working-directory: services/ingestion-api/internal/db/migrations
        run: |
          set -euo pipefail
          fail=0
          for f in *.sql; do
            if ! [[ "$f" =~ ^[0-9]{3,}_[a-z0-9_]+\.sql$ ]]; then
              echo "::error file=$f::filename must match NNN_lower_snake.sql"; fail=1
            fi
            num=${f%%_*}
            if [ "$((10#$num))" -le 0 ]; then
              echo "::error file=$f::version must be > 0"; fail=1
            fi
            if grep -Eiq 'DROP\s+(TABLE|COLUMN)\s+[^;]*;' "$f" \
               && ! grep -Eiq 'DROP\s+(TABLE|COLUMN)\s+IF\s+EXISTS' "$f"; then
              echo "::error file=$f::DROP must use IF EXISTS (I18)"; fail=1
            fi
            begins=$(grep -Eic '^\s*BEGIN\s*;' "$f" || true)
            commits=$(grep -Eic '^\s*COMMIT\s*;' "$f" || true)
            if [ "$begins" -gt 1 ] || [ "$commits" -gt 1 ]; then
              echo "::error file=$f::multiple BEGIN/COMMIT forbidden"; fail=1
            fi
          done
          exit $fail

      - name: Run migration tests
        working-directory: services/ingestion-api
        run: go test ./internal/db/ -run 'TestRun|TestChecksum|TestLoad|TestParse|TestHas' -v -count=1

  apply-triage:
    name: apply-triage-worker
    runs-on: ubuntu-latest
    needs: mirror-drift
    services:
      postgres:
        image: postgres:16
        env:
          POSTGRES_USER: mig
          POSTGRES_PASSWORD: mig
          POSTGRES_DB: migtest
        ports:
          - 5432:5432
        options: >-
          --health-cmd "pg_isready -U mig -d migtest"
          --health-interval 5s
          --health-timeout 5s
          --health-retries 10
    env:
      TEST_DATABASE_URL: postgres://mig:mig@localhost:5432/migtest?sslmode=disable
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.23"
          cache-dependency-path: services/triage-worker/go.sum
      - name: Run migration tests
        working-directory: services/triage-worker
        run: go test ./internal/db/ -v -count=1
.github/workflows/invariants.yml

yaml
name: invariants

on:
  pull_request:
    paths:
      - "tests/invariants/**"
      - "services/**"
      - "packages/agent-core/**"
      - ".github/workflows/invariants.yml"
  push:
    branches: [main]

concurrency:
  group: invariants-${{ github.ref }}
  cancel-in-progress: true

jobs:
  go-invariants:
    name: go-invariants
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16
        env:
          POSTGRES_USER: mig
          POSTGRES_PASSWORD: mig
          POSTGRES_DB: migtest
        ports:
          - 5432:5432
        options: >-
          --health-cmd "pg_isready -U mig -d migtest"
          --health-interval 5s
          --health-timeout 5s
          --health-retries 10
    env:
      TEST_DATABASE_URL: postgres://mig:mig@localhost:5432/migtest?sslmode=disable
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.23"
          cache-dependency-path: |
