# `backend` (`codedock/backend`)

The Codedock control-plane daemon (`codedockd`).

## What belongs here
- `cmd/` — daemon entrypoint (`cmd/main.go`).
- `commands/` — local operator CLI commands.
- `bootstrap/` — application DI graph, listeners, recovery, and startup wiring.
- `database/` — goose SQL migrations (`migrations/`), `sqlc` queries (`queries/`), `embed.go`, and `migrator/`.
- `routes/` — centralized HTTP/WebSocket/MCP/AI route registration.
- `internal/` — flat, cohesive domain packages (`apps`, `auth`, `backups`, `databases`, `deployments`, `domains`, `git`, `monitoring`, `projects`, `servers`, etc.) plus core infrastructure (`docker`, `ssh`, `build`, `bare`, `networking`, `scheduler`, `vault`, `db`, `http`, `app`).
- `tests/` — integration and end-to-end tests.

## Dependency rule
- This is the **only** Go module allowed to depend on Postgres, Echo, Docker SDK, Stripe, WebAuthn, GeoIP, or PostHog.
- Never import `codedock/cli` from `backend/`.
