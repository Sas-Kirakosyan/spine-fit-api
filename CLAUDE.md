# CLAUDE.md

Guidance for working in this repository.

## What this is

**Fitspine API** — a Go backend for a fitness training platform aimed at people training around lower-back problems (L5–S1 disc issues, sciatica, general lower-back pain). The domain twist is safety: exercises carry back-issue restrictions, and users carry back assessments, so the API can filter what is safe for a given user.

Module path: `github.com/yourname/fitspine-api` (placeholder — not yet renamed).

## Stack

| Piece | Choice |
|---|---|
| Language | Go 1.24.1 (`go.mod`) |
| HTTP | Fiber v2 |
| DB | PostgreSQL 15 |
| ORM | GORM (`AutoMigrate`, soft deletes) |
| Auth | JWT (`golang-jwt/jwt/v5`), bcrypt via `golang.org/x/crypto` |
| Arrays | `lib/pq` `pq.StringArray` for Postgres `text[]` |
| Dev env | Docker Compose (postgres + api + pgAdmin) |

## Layout

```
cmd/server/main.go          Entry point: config → DB connect → migrate → routes → listen
internal/config/            Env-driven config (godotenv)
internal/database/          Global *gorm.DB + AutoMigrate list
internal/handlers/          auth, user, exercise, workout
internal/middleware/        auth (JWT), cors, logger
internal/models/            user, exercise, workout
internal/seed/              Exercise + restriction seed data
scripts/seed.go             Standalone seeder (make seed-db)
init.sql                    Postgres init script mounted by compose
```

## Running it

```bash
# Docker (full stack)
docker-compose up -d          # API :8080, pgAdmin :5050 (admin@fitspine.com / admin123)

# Local
cp env.example .env           # set DB_DSN and JWT_SECRET
make deps                     # go mod download && tidy
make run                      # go run cmd/server/main.go

make dev                      # docker-up → wait → seed → run
make build                    # → bin/fitspine-api
make test                     # go test ./...
```

Health check: `GET /health`.

### Environment

| Var | Required | Default |
|---|---|---|
| `APP_PORT` | no | `8080` |
| `APP_ENV` | no | `dev` (`dev` turns on GORM info logging) |
| `DB_DSN` | **yes** | — `config.Load()` calls `log.Fatalf` if missing |
| `JWT_SECRET` | **yes** | — same |

`.env` is loaded via `godotenv` and is optional; missing vars above are still fatal.

## Architecture notes

- **No dependency injection.** Handlers are empty structs (`&handlers.AuthHandler{}`) and reach for the package-level `database.DB`. If you introduce DI, every handler method needs updating at once.
- **JWT secret travels through Fiber locals.** `main.go` sets `c.Locals("jwt_secret", cfg.JWTSecret)` in a global middleware; `middleware.AuthRequired()` type-asserts it back out. That middleware ordering is load-bearing — the assertion panics if the secret middleware is removed or registered after auth.
- **Auth context.** After `AuthRequired()`, `c.Locals("user_id")` is a `uint` and `c.Locals("user_email")` a `string`.
- **Schema is AutoMigrate-driven.** `database.Migrate()` in [internal/database/database.go](internal/database/database.go#L37-L48) is the authoritative list of models. Adding a model means adding it there — there are no migration files.
- **Soft deletes everywhere.** Every model has `DeletedAt gorm.DeletedAt`, so plain queries exclude deleted rows automatically.

## Domain model

- `User` — profile (gender, height, current/goal weight, body-fat %) plus training profile (`training_experience`, `training_frequency` 2–5). Constraints are expressed as GORM `check:` tags, not app-level validation.
- `BackAssessment` — **replaces the older `BackIssue` model.** Per-user, history-friendly (`is_active` flag rather than overwrite). Fields: `back_pain_type` (`l5_s1` / `sciatica` / `general_lower_back`), `pain_level` 0–10, `pain_point` (`leg` / `spine`), `triggers` (`pq.StringArray`), `can_squat_pain_free`. All nullable — MVP lets users skip.
- `Exercise` — category, muscle groups, equipment, difficulty, media URLs, `is_back_friendly`.
- `BackIssueRestriction` — per-exercise restriction keyed by `issue_type` + `severity`. Note it still uses the *old* vocabulary (`l5_s1_disc`, `general_back_pain`) which does **not** match `BackAssessment.BackPainType` (`l5_s1`, `general_lower_back`). Reconcile these before relying on a join between them.
- `WorkoutPlan → Workout → WorkoutExercise`, and `WorkoutSession → WorkoutSessionExercise` for logged sessions.

String enums live as `const` blocks at the top of [internal/models/user.go](internal/models/user.go#L51-L70) — use them instead of literals.

## API surface

Base path `/api/v1`. Public: auth routes and all `/exercises` routes. Everything else requires `Authorization: Bearer <token>`.

```
POST   /auth/register
POST   /auth/login

GET    /user/profile
PUT    /user/profile
GET    /user/back-assessments
POST   /user/back-assessments
PUT    /user/back-assessments/:id
DELETE /user/back-assessments/:id

GET    /exercises
GET    /exercises/categories
GET    /exercises/muscle-groups
GET    /exercises/:id
GET    /exercises/back-friendly     (auth required)

GET    /workouts/plans
POST   /workouts/plans
GET    /workouts/plans/:id
POST   /workouts
POST   /workouts/:id/exercises
POST   /workouts/:id/start
PUT    /workouts/sessions/:id/complete
GET    /workouts/history
```

## Known rough edges

- **`/exercises/back-friendly` is unreachable.** It is registered *after* `/exercises/:id` in [cmd/server/main.go](cmd/server/main.go#L81-L85), so Fiber matches the param route first and the request hits `GetExercise` with `id="back-friendly"`. Move it above `/:id` to fix.
- **`README.md` is stale** — it still documents `/user/back-issues` endpoints and a `BackIssue` model that no longer exist.
- **Dead commented code** — the pre-`BackAssessment` `User`/`BackIssue` definitions sit commented at the top of [internal/models/user.go](internal/models/user.go#L1-L36).
- **`WorkoutPlan` comment is misleading** — user.go ends with a "placeholder/stub" comment for `WorkoutPlan`, but the real definition is in [internal/models/workout.go](internal/models/workout.go#L9).
- **`Exercise.MuscleGroups` is `[]string`, not `pq.StringArray`**, while it maps to Postgres `text[]`. `BackAssessment.Triggers` uses `pq.StringArray` for the same column type. Expect scan issues on the exercise side.
- **Secrets are committed** — `docker-compose.yml` hardcodes the DB password and JWT secret, and a `.env` file is present in the working tree. Fine for local dev, must change before any deploy.
- **No tests exist yet.** `make test` passes vacuously.

## Conventions

- Errors return `c.Status(code).JSON(fiber.Map{"error": ...})`; the global Fiber `ErrorHandler` in `main.go` does the same for unhandled errors.
- Passwords are never serialized (`json:"-"`).
- New seed data goes in `internal/seed/seed.go`; `SeedAll()` runs exercises then restrictions.
- Adding a route: wire it in `main.go`, put the handler on the matching `*Handler` struct in `internal/handlers/`.
