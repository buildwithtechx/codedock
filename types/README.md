# `types` (`codedock/types`)

Zero-dependency shared Go types used across `backend` and `cli`.

## What belongs here
- `app_config.go` — strict parser and validator for per-app `codedock.json` manifests (rejects fractional values in integer fields, allows fractional CPU cores).

## Dependency rule
- **Zero external dependencies.** Standard library only.
- Verified in CI with `GOWORK=off`.
