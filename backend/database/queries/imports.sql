-- name: CreateMigrationSource :exec
INSERT INTO migration_sources (
    id, organization_id, name, ssh_host, ssh_port, ssh_user,
    ssh_auth_method, ssh_key, ssh_password, fingerprint,
    created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
);

-- name: GetMigrationSourceByID :one
SELECT id, organization_id, name, ssh_host, ssh_port, ssh_user,
       ssh_auth_method, ssh_key, ssh_password, fingerprint,
       created_at, updated_at
FROM migration_sources
WHERE id = $1;

-- name: ListMigrationSourcesByOrg :many
SELECT id, organization_id, name, ssh_host, ssh_port, ssh_user,
       ssh_auth_method, ssh_key, ssh_password, fingerprint,
       created_at, updated_at
FROM migration_sources
WHERE organization_id = $1
ORDER BY created_at DESC;

-- name: CountActiveMigrationRunsForSource :one
SELECT COUNT(*)
FROM migration_runs
WHERE source_id = $1
  AND status NOT IN ('completed', 'failed', 'cancelled');

-- name: DeleteMigrationSource :execrows
DELETE FROM migration_sources ms
WHERE ms.id = $1
  AND NOT EXISTS (
      SELECT 1
      FROM migration_runs mr
      WHERE mr.source_id = ms.id
        AND mr.status NOT IN ('completed', 'failed', 'cancelled')
  );

-- name: CreateMigrationRun :exec
INSERT INTO migration_runs (
    id, organization_id, user_id, source_id, source_kind, project_id,
    target_server_id, mode, status, phase, selection, progress,
    logs, prompt, token_hash, error, cancel_requested,
    created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12,
    $13, $14, $15, $16, $17,
    CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
);

-- name: GetMigrationRunByID :one
SELECT id, organization_id, user_id, source_id, source_kind, project_id,
       target_server_id, mode, status, phase, selection, progress,
       logs, prompt, token_hash, error, cancel_requested,
       created_at, updated_at
FROM migration_runs
WHERE id = $1;

-- name: UpdateMigrationRun :exec
UPDATE migration_runs
SET project_id = $2,
    target_server_id = $3,
    mode = $4,
    status = $5,
    phase = $6,
    selection = $7,
    progress = $8,
    logs = $9,
    prompt = $10,
    token_hash = $11,
    error = $12,
    cancel_requested = $13,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: UpdateMigrationRunStatus :exec
UPDATE migration_runs
SET status = $2,
    phase = $3,
    error = $4,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: AppendMigrationRunLogs :exec
UPDATE migration_runs
SET logs = right(logs || $2::text, 65536),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: SetMigrationRunPrompt :exec
UPDATE migration_runs
SET prompt = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: RequestMigrationRunCancel :execrows
UPDATE migration_runs
SET cancel_requested = 1,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
  AND status NOT IN ('completed', 'failed', 'cancelled', 'awaiting_cutover');

-- name: ListMigrationRunsByOrg :many
SELECT id, organization_id, user_id, source_id, source_kind, project_id,
       target_server_id, mode, status, phase, selection, progress,
       logs, prompt, token_hash, error, cancel_requested,
       created_at, updated_at
FROM migration_runs
WHERE organization_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: ListMigrationRunsBySource :many
SELECT id, organization_id, user_id, source_id, source_kind, project_id,
       target_server_id, mode, status, phase, selection, progress,
       logs, prompt, token_hash, error, cancel_requested,
       created_at, updated_at
FROM migration_runs
WHERE source_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: GetActiveMigrationRunForSource :one
SELECT id, organization_id, user_id, source_id, source_kind, project_id,
       target_server_id, mode, status, phase, selection, progress,
       logs, prompt, token_hash, error, cancel_requested,
       created_at, updated_at
FROM migration_runs
WHERE source_id = $1
  AND status NOT IN ('completed', 'failed', 'cancelled')
ORDER BY created_at DESC
LIMIT 1;

-- name: ListActiveMigrationRuns :many
SELECT id, organization_id, user_id, source_id, source_kind, project_id,
       target_server_id, mode, status, phase, selection, progress,
       logs, prompt, token_hash, error, cancel_requested,
       created_at, updated_at
FROM migration_runs
WHERE status NOT IN ('completed', 'failed', 'cancelled', 'awaiting_cutover')
ORDER BY created_at DESC;

-- name: DeleteTerminalMigrationRun :execrows
DELETE FROM migration_runs
WHERE id = $1
  AND status IN ('completed', 'failed', 'cancelled');
