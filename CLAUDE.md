# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
go run ./cmd/api/main.go   # Run the server (applies migrations on startup)
go build ./cmd/api         # Build binary
go test ./...              # Run tests
go fmt ./...               # Format code
go vet ./...               # Static analysis
```

Environment: copy `.env` and fill in `DB_URL` (required) plus optional vars.

## Architecture

```
cmd/api/main.go            # Entry point — connects DB, runs migrations, wires worker pool,
                           #   aggregator, routes, and graceful shutdown
internal/config/           # Loads env vars: APP_PORT, DB_URL, WORKER_COUNT, BATCH_SIZE, AGG_INTERVAL
internal/db/
  db.go                    # pgxpool.Connect()
  migrate.go               # RunMigrations() — runs golang-migrate on startup
  queries.go               # InsertRawEvents (CopyFrom), Upsert* aggregations, Query* reads
internal/event/event.go    # Shared Event struct (own package to avoid import cycles)
internal/worker/pool.go    # Goroutine pool: buffered channel, dual-trigger flush (count + 500ms ticker)
internal/aggregator/       # time.Ticker job — aggregates yesterday's raw_events into summary tables
internal/http/
  handlers.go              # /healthz, /version
  ingest.go                # POST /v1/events → 202 Accepted
  metrics.go               # GET /v1/metrics/dau, /events, /top-paths
migrations/                # golang-migrate SQL files (NNN_name.up.sql / .down.sql)
```

**Request path**: `main.go` → `LoggingMiddleware` → `http.ServeMux` → handler

**Event flow**: HTTP handler → `worker.Pool.Submit` (non-blocking) → buffered channel → worker goroutines → `db.InsertRawEvents` (pgx COPY protocol batch insert)

**Aggregation**: `time.Ticker` fires every `AGG_INTERVAL`, runs upserts for yesterday's date into `daily_event_counts`, `daily_active_users`, `events_per_path`.

## Migrations

Migrations live in `migrations/` and are applied automatically at server startup via `db.RunMigrations`. To add a new migration:

```
migrations/000003_your_change.up.sql
migrations/000003_your_change.down.sql
```

golang-migrate tracks applied versions in a `schema_migrations` table.
