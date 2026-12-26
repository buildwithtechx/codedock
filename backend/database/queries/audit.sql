-- name: CreateAuditLog :exec
INSERT INTO audit_logs (id, user_id, action, resource, details, ip_address)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: ListAuditLogs :many
SELECT al.id, al.user_id, al.action, al.resource, al.details, al.ip_address, al.created_at,
       COALESCE(u.name, '') AS actor_name, COALESCE(u.email, '') AS actor_email
FROM audit_logs al
LEFT JOIN users u ON al.user_id = u.id
ORDER BY al.created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListAuditActors :many
SELECT DISTINCT u.id, COALESCE(u.name, '') AS name, COALESCE(u.email, '') AS email
FROM audit_logs al
JOIN users u ON al.user_id = u.id
ORDER BY name ASC;

-- name: GetAuditSettings :one
SELECT organization_id, enabled, retention_days, updated_at
FROM audit_settings
WHERE organization_id = $1;

-- name: UpsertAuditSettings :one
INSERT INTO audit_settings (organization_id, enabled, retention_days, updated_at)
VALUES (
    $1,
    $2,
    CASE WHEN sqlc.arg(retention_days)::int > 0 THEN sqlc.arg(retention_days)::int ELSE 90 END,
    CURRENT_TIMESTAMP
)
ON CONFLICT (organization_id) DO UPDATE SET
    enabled = EXCLUDED.enabled,
    retention_days = CASE WHEN sqlc.arg(retention_days)::int > 0 THEN sqlc.arg(retention_days)::int ELSE audit_settings.retention_days END,
    updated_at = CURRENT_TIMESTAMP
RETURNING retention_days;

-- name: ResolveAuditResourceNames :many
SELECT resources.id, resources.name, resources.type
FROM (
    SELECT p.id, p.name, 'project'::text AS type FROM projects p
    UNION ALL
    SELECT s.id, s.name, 'service'::text AS type FROM app_services s
    UNION ALL
    SELECT srv.id, srv.name, 'server'::text AS type FROM servers srv
    UNION ALL
    SELECT d.id, d.name, 'database'::text AS type FROM databases d
    UNION ALL
    SELECT o.id, o.name, 'organization'::text AS type FROM organizations o
    UNION ALL
    SELECT u.id, u.name, 'user'::text AS type FROM users u
) AS resources
WHERE resources.id = ANY($1::text[]);

-- name: SearchAuditProjectIDsByName :many
SELECT id
FROM projects
WHERE LOWER(name) LIKE $1
LIMIT $2;

-- name: SearchAuditServerIDsByName :many
SELECT id
FROM servers
WHERE LOWER(name) LIKE $1
LIMIT $2;

-- name: SearchAuditDatabaseIDsByName :many
SELECT id
FROM databases
WHERE LOWER(name) LIKE $1
LIMIT $2;

-- name: SearchAuditAppServiceIDsByName :many
SELECT id
FROM app_services
WHERE LOWER(name) LIKE $1
LIMIT $2;

-- name: CreateOperation :exec
INSERT INTO operations (
    id, user_id, project_id, kind, target, status, effects,
    encrypted_payload, snapshot, token_hash, expires_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12
);

-- name: GetOperationByID :one
SELECT id, user_id, project_id, kind, target, status, phase, effects,
       encrypted_payload, snapshot, token_hash, error, logs, expires_at, updated_at
FROM operations
WHERE id = $1;

-- name: ListOperationsByProjectAndUser :many
SELECT id, user_id, project_id, kind, target, status, phase, effects,
       error, logs, expires_at, updated_at
FROM operations
WHERE (project_id = $1::text OR $1::text = '')
  AND user_id = $2
ORDER BY updated_at DESC
LIMIT 100;

-- name: ClaimOperation :execrows
UPDATE operations
SET status = 'RUNNING',
    phase = 'PREPARING',
    updated_at = $1
WHERE id = $2
  AND status = 'REVIEWED'
  AND snapshot = $3
  AND expires_at > $4;

-- name: ObserveOperation :execrows
UPDATE operations
SET status = $1,
    phase = $2,
    error = $3,
    logs = right(logs || $4::text, 65536),
    updated_at = $5
WHERE id = $6
  AND status IN ('RUNNING', 'CANCELLING');

-- name: CancelReviewedOperation :execrows
UPDATE operations
SET status = 'CANCELLED',
    phase = 'CANCELLED',
    logs = right(logs || $1::text, 65536),
    updated_at = $2
WHERE id = $3
  AND status = 'REVIEWED';

-- name: RecoverActiveOperations :exec
UPDATE operations
SET status = 'INTERRUPTED',
    error = 'Daemon restarted during execution. Inspect the target and prepare again before retrying.',
    updated_at = $1
WHERE status IN ('RUNNING', 'CANCELLING');
