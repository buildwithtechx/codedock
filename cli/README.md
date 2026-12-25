# `cli` (`codedock/cli`)

The lightweight remote CLI (`codedock`) and Go HTTP SDK (`cli/client`).

## What belongs here
- `main.go` and command files — Cobra subcommands (`login`, `project`, `apps`, `db`, `deploy`, `compose`, `servers`, etc.).
- `client/` — HTTP API client talking to a remote `codedockd` instance.
- `config/` — local CLI session/config storage.
- `archive.go` — pure-stdlib tar.gz directory packager.

## Dependency rule
- Keep this module tiny (Cobra, UUID, `x/term`, and `codedock/types`).
- **Never** import `codedock/backend` — verified in CI with `GOWORK=off`.
