# Go API boilerplate
Applies to this entire repository. Commands run from the repository root.
Go 1.27, Gin, PostgreSQL/pgx, SQLC, Redis, slog, Prometheus, Swagger.
Use the item module as the example. Route → handler → service → repository → SQLC.
Keep platform and pkg independent of feature modules. Wire in internal/app/container.go.
Use English identifiers/comments/messages. Keep DTOs separate from domain entities.
Services normalize and validate inputs, map repository sentinels to application errors.
Repositories use database.Executor(ctx, pool) to participate in transactions.
SQL changes require paired migrations and regeneration; never hand-edit generated SQLC or docs.
Auth and user modules are generic infrastructure features. Item remains the independent CRUD example.
User CRUD requires an authenticated active account. No account hierarchy exists.
Hash passwords only via security helpers. Never expose hashes/tokens in logs.
Protect private routes with AuthenticateAccount, not token validation alone.
Session writes acquire the user row before token rows. Keep that lock order.
No tenancy is implemented.
Do not assume public sample routes provide access control.
Run go test ./..., go test -race ./..., go vet ./..., and go build ./cmd/api after logic changes.
Use task sqlc and task swagger after changing SQL or Swagger annotations.
Add tests for use cases and error paths. Integration tests require TEST_DATABASE_URL and TEST_REDIS_ADDR.
Keep secrets in .env and out of deliverables. Update .env.example with config changes.

Cache keys must pass through Cache.Key, including Lua scripts and raw Client commands.
Profile cache fills use snapshot generations; never add an unconditional profile SET.

Startup account seeding is optional and insert-only. Never reset existing credentials,
restore soft-deleted identities, or create privileged roles as part of seeding.
Read the seed password from configuration; never include a password default or log it.

