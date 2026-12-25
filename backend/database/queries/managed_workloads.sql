-- name: ListManagedWorkloadsByServer :many
SELECT id, server_id, organization_id, name, unit_name, kind, encrypted_command, working_dir, encrypted_env, restart_policy, status, idempotency_key, last_error, created_by, created_at, updated_at
FROM managed_workloads
WHERE server_id = $1 AND status <> 'deleted'
ORDER BY created_at DESC, id DESC
LIMIT 101;

-- name: GetManagedWorkload :one
SELECT id, server_id, organization_id, name, unit_name, kind, encrypted_command, working_dir, encrypted_env, restart_policy, status, idempotency_key, last_error, created_by, created_at, updated_at
FROM managed_workloads
WHERE server_id = $1 AND id = $2;

-- name: GetManagedWorkloadByIdempotencyKey :one
SELECT id, server_id, organization_id, name, unit_name, kind, encrypted_command, working_dir, encrypted_env, restart_policy, status, idempotency_key, last_error, created_by, created_at, updated_at
FROM managed_workloads
WHERE server_id = $1 AND idempotency_key = $2 AND idempotency_key <> '';

-- name: CreateManagedWorkload :exec
INSERT INTO managed_workloads (
    id, server_id, organization_id, name, unit_name, kind,
    encrypted_command, working_dir, encrypted_env, restart_policy,
    status, idempotency_key, last_error, created_by, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16);

-- name: UpdateManagedWorkloadStatus :execrows
UPDATE managed_workloads
SET status = $3, last_error = $4, updated_at = $5
WHERE server_id = $1 AND id = $2;

-- name: DeleteManagedWorkload :execrows
DELETE FROM managed_workloads
WHERE server_id = $1 AND id = $2;
