## Quick orientation for AI coding agents

This repo is a Go (1.21+) backend using Fiber (HTTP), GORM (Postgres) and JWT auth. The entrypoint is `cmd/server/main.go` which: loads config, connects to Postgres, runs `AutoMigrate`, wires middleware and registers handlers under `/api/v1`.

Key files to read first

- `cmd/server/main.go` — app lifecycle, route groups, where middleware/handlers are wired
- `internal/config/config.go` — env-driven configuration. `DB_DSN` and `JWT_SECRET` are required (fatal if missing). `godotenv` loads `.env` if present.
- `internal/database/database.go` — `Connect(cfg)` and `Migrate()` are called at startup; GORM + Postgres.
- `internal/middleware/auth.go` — JWT parsing behavior (expects `Authorization: Bearer <token>`) and places `user_id` / `user_email` in `c.Locals`.
- `internal/handlers/*.go` — handler patterns (struct types, but handlers use package-level `database.DB` rather than DI).
- `internal/models/*.go` — canonical schema. `AutoMigrate` runs on these models at startup.
- `internal/seed/seed.go` and `scripts/seed.go` — seeding patterns (used by `make seed-db`).

How to run (discovered from README + Makefile)

- Docker (recommended): `docker-compose up -d` — this starts Postgres + pgAdmin + app container if configured. API: http://localhost:8080, pgAdmin: http://localhost:5050
- Local dev (recommended flow):
  1. `cp env.example .env` and edit `.env` to set `DB_DSN` and `JWT_SECRET`.
  2. `go mod download` or `make deps` to fetch modules.
  3. `make run` or `go run cmd/server/main.go` — the app will call `database.Connect(cfg)` and `database.Migrate()` on startup.
- Dev orchestration: `make dev` will `docker-up`, wait, run `seed-db`, then start the app.

Environment and failure modes to watch for

- `internal/config.Load()` uses `mustEnv` for `DB_DSN` and `JWT_SECRET` and will `log.Fatalf` if missing — ensure these exist before starting.
- `database.Connect` will `log.Fatal` on DB connection failure. When using Docker, ensure Postgres container is healthy before `make run` (or use `make dev`).

Patterns & conventions specific to this repo

- Handlers are defined as structs (e.g. `AuthHandler`) but code creates them without manually injecting a DB. The handlers refer to `database.DB` (package-level global). When changing handler wiring, update usages accordingly.
- JWT secret is placed into Fiber locals early in `main.go` and expected by middleware/handlers via `c.Locals("jwt_secret")`.
- Models use GORM tags and `DeletedAt gorm.DeletedAt` for soft deletes; `AutoMigrate` is authoritative for schema changes in this repo.
- Seeding is performed by `scripts/seed.go` (invoked by `make seed-db`) and `internal/seed/seed.go` holds the seed content. Use those for sample data.

Tests and quick verification

- `make test` runs `go test ./...`.
- Quick local build: `make build` (produces `bin/fitspine-api`) or `go build -o bin/fitspine-api cmd/server/main.go`.

Common edits you might be asked to make

- Add new routes: update `cmd/server/main.go` to wire handlers and route groups.
- Add model fields: update `internal/models/*.go` and then ensure `database.Migrate()` will pick up changes; ensure seeding updated if necessary.
- Change auth behavior: update `internal/middleware/auth.go` and check places that read `c.Locals("user_id")`.

Examples to reference while coding

- To find where a route is implemented, search for handler names like `GetProfile`, `Register`, `Login` in `internal/handlers`.
- To understand DB usage, inspect `internal/database/database.go` and references to `database.DB` across handlers.

If anything is missing or unclear

- I can add brief snippets for common tasks (e.g., adding a migration-safe model change, running the app against Docker Postgres, or an example `.env` DB_DSN). Ask which area you want expanded.

— end of instructions —
