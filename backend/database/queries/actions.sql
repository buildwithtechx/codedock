-- name: ListActionWorkflows :many
SELECT id, project_id, name, description, trigger, yaml, enabled, created_at, updated_at
FROM action_workflows
ORDER BY created_at DESC;

-- name: GetActionWorkflow :one
SELECT id, project_id, name, description, trigger, yaml, enabled, created_at, updated_at
FROM action_workflows
WHERE id = $1;

-- name: CreateActionWorkflow :exec
INSERT INTO action_workflows (id, project_id, name, description, trigger, yaml, enabled, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: DeleteActionWorkflow :execrows
DELETE FROM action_workflows WHERE id = $1;

-- name: ListActionRuns :many
SELECT id, workflow_id, name, number, status, triggered_by, runner_id, logs, started_at, finished_at, duration_seconds, created_at, updated_at
FROM action_runs
ORDER BY created_at DESC;

-- name: ListActionRunsByWorkflow :many
SELECT id, workflow_id, name, number, status, triggered_by, runner_id, logs, started_at, finished_at, duration_seconds, created_at, updated_at
FROM action_runs
WHERE workflow_id = $1
ORDER BY created_at DESC;

-- name: GetActionRun :one
SELECT id, workflow_id, name, number, status, triggered_by, runner_id, logs, started_at, finished_at, duration_seconds, created_at, updated_at
FROM action_runs
WHERE id = $1;

-- name: NextActionRunNumber :one
SELECT COALESCE(MAX(number), 0)::int + 1
FROM action_runs
WHERE workflow_id = $1;

-- name: CreateActionRunAutoNumber :one
INSERT INTO action_runs (id, workflow_id, name, number, status, triggered_by, runner_id, logs, started_at, finished_at, duration_seconds, created_at, updated_at)
SELECT $1, $2, $3, COALESCE(MAX(number), 0)::int + 1, $4, $5, $6, $7, $8, $9, $10, $11, $12
FROM action_runs
WHERE workflow_id = $2
RETURNING number;

-- name: CreateActionRun :exec
INSERT INTO action_runs (id, workflow_id, name, number, status, triggered_by, runner_id, logs, started_at, finished_at, duration_seconds, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: UpdateActionRunStatus :execrows
UPDATE action_runs
SET status = $2, finished_at = $3, updated_at = $4
WHERE id = $1;

-- name: DeleteActionRun :execrows
DELETE FROM action_runs WHERE id = $1;

-- name: ListActionRunners :many
SELECT id, name, server_id, cloud_pool_id, kind, mode, image, status, labels_json, config_json, enabled, error, last_heartbeat, created_at, updated_at
FROM action_runners
ORDER BY created_at DESC;

-- name: GetActionRunner :one
SELECT id, name, server_id, cloud_pool_id, kind, mode, image, status, labels_json, config_json, enabled, error, last_heartbeat, created_at, updated_at
FROM action_runners
WHERE id = $1;

-- name: CreateActionRunner :exec
INSERT INTO action_runners (id, name, server_id, cloud_pool_id, kind, mode, image, status, labels_json, config_json, enabled, error, last_heartbeat, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15);

-- name: TouchActionRunnerHeartbeat :exec
UPDATE action_runners
SET status = $2, last_heartbeat = $3, updated_at = $4
WHERE id = $1;

-- name: DeleteActionRunner :execrows
DELETE FROM action_runners WHERE id = $1;

-- name: ListActionJobsByRun :many
SELECT id, run_id, runner_id, name, status, spec_json, result_json, logs, started_at, finished_at, duration_seconds, created_at, updated_at
FROM action_jobs
WHERE run_id = $1
ORDER BY created_at ASC;

-- name: CreateActionJob :exec
INSERT INTO action_jobs (id, run_id, runner_id, name, status, spec_json, result_json, logs, started_at, finished_at, duration_seconds, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: UpdateActionJobStatus :execrows
UPDATE action_jobs
SET status = $2, result_json = $3, logs = $4, finished_at = $5, duration_seconds = $6, updated_at = $7
WHERE id = $1;

-- name: CreateActionRunnerSession :exec
INSERT INTO action_runner_sessions (id, runner_id, token_hash, status, capabilities_json, last_heartbeat_at, expires_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: GetActionRunnerSession :one
SELECT id, runner_id, token_hash, status, capabilities_json, last_heartbeat_at, expires_at, created_at, updated_at
FROM action_runner_sessions
WHERE id = $1;

-- name: HeartbeatActionRunnerSession :execrows
UPDATE action_runner_sessions
SET status = $2, capabilities_json = $3, last_heartbeat_at = $4, expires_at = $5, updated_at = $6
WHERE id = $1 AND runner_id = $7;

-- name: ListActionEventsByRun :many
SELECT id, run_id, job_id, runner_id, kind, message, payload_json, created_at
FROM action_events
WHERE run_id = $1
ORDER BY created_at ASC;

-- name: CreateActionEvent :exec
INSERT INTO action_events (id, run_id, job_id, runner_id, kind, message, payload_json, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: CreateActionCommand :exec
INSERT INTO action_commands (id, runner_id, session_id, run_id, job_id, kind, payload_json, status, result_json, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: ListActionCommandsByRunner :many
SELECT id, runner_id, session_id, run_id, job_id, kind, payload_json, status, result_json, leased_at, completed_at, created_at, updated_at
FROM action_commands
WHERE runner_id = $1
ORDER BY created_at ASC;

-- name: RequeueExpiredActionCommands :execrows
UPDATE action_commands ac
SET status = 'pending', session_id = NULL, leased_at = NULL, updated_at = $2
WHERE ac.runner_id = $1
  AND ac.status = 'leased'
  AND (
      ac.session_id IS NULL
      OR NOT EXISTS (
          SELECT 1 FROM action_runner_sessions s
          WHERE s.id = ac.session_id
            AND s.runner_id = ac.runner_id
            AND s.status NOT IN ('expired', 'closed', 'revoked')
            AND s.expires_at > $2
      )
  );

-- name: LeasePendingActionCommands :many
WITH pending AS (
    SELECT ac.id
    FROM action_commands ac
    WHERE ac.runner_id = $1 AND ac.status = 'pending'
    ORDER BY ac.created_at ASC
    LIMIT $2
    FOR UPDATE SKIP LOCKED
)
UPDATE action_commands c
SET status = 'leased', session_id = $3, leased_at = $4, updated_at = $4
FROM pending p
WHERE c.id = p.id
  AND (
      $3::text IS NULL
      OR EXISTS (
          SELECT 1 FROM action_runner_sessions s
          WHERE s.id = $3
            AND s.runner_id = $1
            AND s.status NOT IN ('expired', 'closed', 'revoked')
            AND s.expires_at > $4
      )
  )
RETURNING c.id, c.runner_id, c.session_id, c.run_id, c.job_id, c.kind, c.payload_json, c.status, c.result_json, c.leased_at, c.completed_at, c.created_at, c.updated_at;

-- name: CompleteActionCommand :execrows
UPDATE action_commands
SET status = $2, result_json = $3, completed_at = $4, updated_at = $4
WHERE id = $1
  AND runner_id = $5
  AND status = 'leased'
  AND session_id = $6;
