# Go API Boilerplate

A reusable Go backend with Gin, PostgreSQL, sqlc, Redis, JWT authentication, account management, and an Item CRUD example. The project includes Docker Compose, Swagger, Prometheus, Grafana, and optional Go profiling.

## Branch editions

| Branch | File management | In-app notifications |
| --- | --- | --- |
| [main](https://github.com/mohsen104/go-api-boilerplate/tree/main) | Yes | Yes |
| [full](https://github.com/mohsen104/go-api-boilerplate/tree/full) | Yes | Yes |
| [file-management](https://github.com/mohsen104/go-api-boilerplate/tree/file-management) | Yes | |
| [notifications](https://github.com/mohsen104/go-api-boilerplate/tree/notifications) | | Yes |
| [core](https://github.com/mohsen104/go-api-boilerplate/tree/core) | | |

## Quick start

Copy `.env.example` to `.env` and replace the development credentials before deployment.

```bash
cp .env.example .env
docker compose up --build -d
docker compose ps -a
```

On PowerShell, use `Copy-Item .env.example .env`. The migration service applies the schema before the API starts. A successful migration container exits with status 0. Keep the existing Compose project name and volumes when upgrading the same edition.

| Service | Default address |
| --- | --- |
| API | http://localhost:8000 |
| Swagger UI | http://localhost:8000/swagger/index.html |
| PostgreSQL | localhost:55432 |
| Redis | localhost:56379 |
| pgAdmin | http://localhost:5050 |
| Redis Insight | http://localhost:5540 |
| Grafana | http://localhost:3001 |
| Prometheus | http://localhost:9090 |
| pprof | http://127.0.0.1:6060/debug/pprof/ |

Swagger is available outside production. Host ports bind to loopback by default. Change the corresponding host port variables in `.env` if they are occupied. Expose the API through a trusted TLS proxy when deploying remotely, and restrict access to diagnostics and management interfaces.

## Authentication and users

Routes below use the `/api/v1` prefix by default.

| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/auth/register` | Register with name, email, and password |
| POST | `/auth/login` | Obtain access and refresh tokens |
| POST | `/auth/refresh` | Rotate the refresh token |
| POST | `/auth/logout` | Revoke the current refresh session |
| POST | `/auth/logout-all` | Revoke all refresh sessions |
| GET | `/me` | Fetch the current profile |
| POST / GET | `/users` | Create or list users |
| GET / PATCH / DELETE | `/users/:id` | Fetch, update, or soft-delete a user |

Send access tokens as `Authorization: Bearer <token>`. The API returns a 401 challenge for missing or invalid credentials. Account CRUD is available to every authenticated active account. Add a product-specific authorization policy before exposing account administration to untrusted users. The profile cache uses Redis with generation-aware updates and a database fallback.

To seed an initial account, set `SEED_USER_ENABLED=true`, `SEED_USER_NAME`, `SEED_USER_EMAIL`, and `SEED_USER_PASSWORD` in `.env`. The password must be 12–128 characters. Seeding inserts a missing account, preserves existing passwords, and does not restore deleted accounts. The default name `admin` grants no special privileges.

## Item CRUD example

| Method | Path |
| --- | --- |
| POST / GET | `/api/v1/items` |
| GET / PATCH / DELETE | `/api/v1/items/:id` |

```bash
curl -X POST http://localhost:8000/api/v1/items \
  -H 'Content-Type: application/json' \
  -d '{"name":"Sample item","description":"Example record","active":true}'
curl 'http://localhost:8000/api/v1/items?search=Sample&active=true&sort_by=name&sort_dir=asc&page=1&limit=20'
```

Names are trimmed, limited to 100 characters, and unique among active records under the database collation. Descriptions allow up to 2,000 characters. PATCH preserves omitted fields. The list supports pagination, search, active filtering, and sorting by name or creation date. Delete is soft.

## Monitoring and local tools

```bash
docker compose --profile monitoring up --build -d
python3 scripts/check_monitoring.py
```

Grafana dashboards and the Prometheus data source are provisioned automatically. Configure local credentials using `GRAFANA_ADMIN_USER` and `GRAFANA_ADMIN_PASSWORD`. See [Monitoring](grafana/README.md).

- `/live` reports process liveness. `/ready` and `/health` return 503 when required dependencies are unavailable. `/metrics` exposes Prometheus data.
- Enable the separate pprof listener with `task pprof-run` or the Compose overlay documented in [Profiling](docs/profiling/README.md).
- pgAdmin creates a server entry for `postgres:5432`. Sign in with the `PGADMIN_DEFAULT_*` settings and use `POSTGRES_PASSWORD` to connect.
- Redis Insight preconfigures `redis:6379` using the Compose project name and Redis database settings.

## Private file management

RustFS is included in Compose. The API initializes a private bucket and stores metadata and quotas in PostgreSQL. Files are owner-scoped. The defaults are 10 MiB per file, 100 MiB per account, two minutes per upload, and five minutes per download. The RustFS API and console use host ports 9000 and 9001. See [File management](docs/files/README.md) for routes, examples, and cleanup behavior.

## In-app notifications

PostgreSQL stores shared content and per-recipient inbox state. SSE and namespaced Redis Pub/Sub synchronize tabs, devices, and API replicas. Send through `internal/contracts/notification.Sender` or the `notify` CLI. The module provides ten authenticated user endpoints. Four management routes require both an opt-in setting and a product-supplied authorizer. Groups and roles require a product recipient resolver. See [Notifications](docs/notifications/README.md) for routes, examples, metrics, and the browser client.

## Development

Use Go 1.27 or newer and optionally [Task](https://taskfile.dev/). For a new project, change the Go module path and use a distinct application name, database, Compose project name, and secrets. Redis keys default to an `APP_NAME:APP_ENV` namespace. Only configure `HTTP_TRUSTED_PROXIES` for proxies you control.

```bash
python3 scripts/rename_module.py github.com/your-org/your-project
go mod tidy
task sqlc
task swagger
go test ./...
```

For a native API process, start dependencies with Compose, apply migrations, and run Go locally.

```bash
docker compose up -d postgres redis rustfs
docker compose run --rm migrate
go run ./cmd/api
```

Set `POSTGRES_HOST=localhost`, `POSTGRES_PORT=55432`, and `REDIS_ADDR=localhost:56379` in the local `.env`. To migrate without Compose, set `DB_URL` to the target database URL and run `task migrate-up`. URL-encode special characters in the connection URL.

Use a separate PostgreSQL database or volume for each branch edition. The editions ship different migration sets. Check the applied schema before switching an existing database between editions.

Feature code lives in `internal/modules`, the composition root in `internal/app`, SQL in `sql/queries`, and migrations in `migrations`. Use the Item module as a reference. Regenerate sqlc and Swagger artifacts after changing SQL or route annotations. Use `TxManager.WithinTx` for atomic multi-step writes and pass its context to each repository.

## Verification

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./cmd/...
```

Integration tests use disposable services. Set `TEST_DATABASE_URL` and `TEST_REDIS_ADDR`. File integration tests also require `TEST_S3_ENDPOINT`, `TEST_S3_ACCESS_KEY`, and `TEST_S3_SECRET_KEY`. The test database account needs permission to create schemas. Run `task integration` with these settings. GitHub Actions checks formatting, tests, builds, generated artifacts, and the monitoring stack.
