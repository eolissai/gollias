# gollias

Go HTTP server (module: `github.com/eolissai/gollias`).

## Requirements

- Go 1.27.3 (see `go.mod`)
- Postgres — only needed by the database helpers in `internal/config/database`

## Run

```bash
go run ./cmd/server
curl localhost:8080/healthz
# {"success":true,"code":"S-000","data":{"status":"ok"}}
```

## Configuration

Set via environment variables:

| Variable      | Default      |
| ------------- | ------------ |
| `SERVER_PORT` | `:8080`      |
| `LOG_LEVEL`   | `info`       |
| `DB_HOST`     | `localhost`  |
| `DB_PORT`     | `5432`       |
| `DB_USER`     | `postgres`   |
| `DB_PASSWORD` | _(empty)_    |
| `DB_NAME`     | `postgres`   |
| `DB_SSLMODE`  | `disable`    |
| `DB_TIMEZONE` | `UTC`        |

## Structure

- `cmd/server` — HTTP server entrypoint (graceful shutdown on SIGINT/SIGTERM)
- `cmd/cli` — CLI entrypoint (stub)
- `internal/server` — routing (`GET /healthz`)
- `internal/middleware` — request ID, logging, panic recovery
- `internal/httpx` — JSON response envelope (`success`/`code`/`data`)
- `internal/config` — environment, `slog` logger, GORM/Postgres + `Migrate()`
