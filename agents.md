# Agent Instructions

## Code Style

- **Max 350 lines per file.** If a file exceeds this, extract helpers, adapters, or types into separate files.
- **One component per file.** Never cram thousands of lines into a single file. Break components down into individual files.
- **Name files in `kebab-case`** (e.g. `project-card.tsx`, `use-logs-stream.ts`).
- Use named exports over default exports.
- **No comments or GoDoc/JSDoc allowed.** Code should be self-explanatory. If logic is truly non-obvious, refactor to make it clear rather than adding a comment.

## Workflow

- **Do not run build or test commands after every change.** Just make the code change. If something breaks, the user will say so.
- Run `npm run fmt` (`go fmt ./...` and `npm run format:fix`) before committing or finishing a session. NEVER run `prettier` (`npx prettier`) — Biome is our strict formatter.
- **Before pushing or opening a PR:** Run `cubic review` (or `cubic review --base main --json` — PRs target `main` from `dev`) to catch review issues locally, fix valid findings, and validate GitHub Actions workflows with `act -l` (or `act pull_request -j <job>` when verifying workflow changes locally).
- Prefer `read`/`grep`/`glob` tools over `bash` for file exploration.
- When making edits, read the file first, then use `edit` for targeted changes.

## Stack

| Layer                | Tech                                                                         |
| -------------------- | ---------------------------------------------------------------------------- |
| Frontend (dashboard) | React 19, TanStack Router, TanStack Query, Radix UI, Tailwind CSS v4, Vite   |
| Desktop (app)        | Tauri 2.0 (Rust native wrapper for `apps/dashboard/dist`)                    |
| Backend              | Go (`cmd`, `internal/`)                                                      |
| State (dashboard)    | Zustand, TanStack Query, Zod validation                                      |
| Styling (dashboard)  | `tailwind-merge` + `clsx` + `class-variance-authority` for class composition |

## Conventions

- **Dashboard routes** live in `apps/dashboard/src/routes/` following TanStack Router file conventions. Generated route tree is in `routeTree.gen.ts` — do not edit by hand.
- **Dashboard components** go in `apps/dashboard/src/components/`, grouped by domain (e.g. `projects/`, `databases/`, `ui/`).
- **Hooks** go in `apps/dashboard/src/hooks/`.
- **Lib/utils** go in `apps/dashboard/src/lib/`.
- **Desktop App** lives in `apps/desktop/` (Tauri 2.0 Rust app shell).
- Use Tailwind CSS v4 `@theme` directives for design tokens; avoid custom CSS where Tailwind utilities suffice.
- **State Management:** Use standard Zustand (`create`) for global UI state. No wrappers, shortcuts, or legacy APIs.
- **Data Tables:** Use `@tanstack/react-table` for data grid components.
- **Telemetry:** Use `posthog-js` and `@posthog/react`. Integrations go in `apps/dashboard/src/integrations/`.
- **Format strictly with Biome** (`npm run format:fix` / `biome check --write apps`) and `go fmt ./...`. NEVER use Prettier (`npx prettier`).

## Go Conventions & Architecture

- **Self-Contained Domain-Oriented Modular Monolith (`internal/`):**
  - `internal/modules/` — Self-contained domain modules (`apps`, `auth`, `clusters`, `databases`, `deployments`, `git`, `monitoring`, `projects`, `servers`, `system`, `users`, etc.) containing models, repositories, services, handlers, and routes.
  - `internal/platform/` — Infrastructure drivers and runtime execution utilities (`bare`, `build`, `database`, `docker`, `networking`, `notifications`, `observability`, `scheduler`, `ssh`, `storage`, `vault`).
  - `internal/deploy/` — Container deployment runtime, rollout state machine, cutover decider, autoscaler.
  - `internal/adapters/` — Integration adapters between modules and runtime engines.
  - `internal/http/` — HTTP transport layer, Echo setup, CORS, and auth middleware wiring.
  - **Strict File Size Cap:** Every `.go` file **MUST be <= 300 LOC**.
  - **Zero Legacy Imports:** No imports of `internal/models`, `internal/repositories`, `internal/services`, `internal/handlers`, or `internal/engine`.
- **Consumer-Defined Interfaces:** Define narrow interfaces where consumed (`Accept interfaces, return structs`).
- **Max 350 lines per file:** If a file exceeds 350 lines, split into smaller focused files.
- **No comments or GoDoc allowed:** Code must be self-explanatory without comments.
- **File naming:** lowercase snake_case (`container_health.go`).
- **Package naming:** short, lowercase, single word (`cron`, `auth`, `apikeys`).
- **Error handling:** always check errors; wrap with `fmt.Errorf("context: %w", err)`.
- **No global state.** Pass dependencies via struct fields — wire up in `backend/main.go`.
- **JSON tags** on every exported struct field.
- Use `pgx/v5/stdlib` over `database/sql` for Postgres. No SQLite drivers or dialect helpers.
- Use official `github.com/docker/docker/client` for Docker SDK. Use `gorilla/websocket` for WebSocket upgrades.
- Avoid `init()` functions. Use explicit constructor functions instead.
- **Testing:** Unit tests stay co-located with their source files (`service_test.go`). New domain packages must include tests for their service/handler logic.

## Apps & Workspaces

```sh
npm run dev              # starts backend daemon + dashboard dev server concurrently (http://localhost:3000)
npm run build            # builds apps/dashboard/dist and Go binary bin/codedockd
npm run fmt              # runs go fmt ./... and root Biome formatter
npm run generate-routes  # regenerate TanStack route tree
```

**Conventions:**

- Routes live in `apps/dashboard/src/routes/` — TanStack Router file conventions.
- Add shadcn/Radix UI components via `npx shadcn@latest add button`.
- Components go in `apps/dashboard/src/components/ui/`. Prefer existing Radix over building from scratch.
