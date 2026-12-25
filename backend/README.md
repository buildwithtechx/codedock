# `backend` (`codedock/backend`)

The Codedock control-plane daemon (`codedockd`).

## What belongs here
- `main.go` — daemon entrypoint (`codedockd`).
- `bootstrap/` — application DI graph, recovery, and startup wiring.
- `commands/` — local operator CLI commands.
- `configs/` — environment and configuration loading.
- `database/` — goose SQL migrations (`migrations/`), `sqlc` queries (`queries/`), `embed.go`, and `migrator/`.
- `jobs/` — background cron schedules and leadership election.
- `listeners/` — event hooks, alert wiring, and access-log collection.
- `routes/` — centralized HTTP/WebSocket/MCP/AI route registration.
- `internal/` — flat, cohesive domain packages (`apps`, `auth`, `backups`, `databases`, `deployments`, `domains`, `git`, `monitoring`, `projects`, `servers`, etc.) plus core infrastructure (`docker`, `ssh`, `build`, `bare`, `networking`, `scheduler`, `vault`, `db`, `http`, `app`).
- `tests/` — integration and end-to-end tests.

## Dependency rule
- This is the **only** Go module allowed to depend on Postgres, Echo, Docker SDK, Stripe, WebAuthn, GeoIP, or PostHog.
- Never import `codedock/cli` from `backend/`.
