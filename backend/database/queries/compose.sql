-- Queries for internal/compose/repository.go.

-- name: ListComposeStacks :many
SELECT id, project_id, environment_id, name, revision, status, error, results, updated_at
FROM compose_stacks
WHERE project_id = $1
ORDER BY name;

-- name: GetComposeStack :one
SELECT id, project_id, environment_id, name, encrypted_config, revision, status, error, results, updated_at
FROM compose_stacks
WHERE project_id = $1 AND id = $2;

-- name: CreateComposeStack :execrows
INSERT INTO compose_stacks (id, project_id, environment_id, name, encrypted_config, revision, updated_at)
SELECT sqlc.arg(id)::text, sqlc.arg(project_id)::text, sqlc.arg(environment_id)::text, sqlc.arg(name)::text, sqlc.arg(encrypted_config)::text, 1, sqlc.arg(updated_at)::text
WHERE EXISTS (
    SELECT 1
    FROM environments e
    WHERE e.id = sqlc.arg(environment_id)::text AND e.project_id = sqlc.arg(project_id)::text
);

-- name: UpdateComposeStack :execrows
UPDATE compose_stacks
SET name = $1,
    encrypted_config = $2,
    revision = revision + 1,
    updated_at = $3,
    status = 'saved',
    error = ''
WHERE id = $4
  AND project_id = $5
  AND environment_id = $6
  AND revision = $7
  AND status NOT IN ('PREPARING', 'BACKING_UP', 'BUILDING', 'STARTING', 'READINESS');

-- name: ClaimComposeStack :execrows
UPDATE compose_stacks
SET status = 'PREPARING', error = '', updated_at = $1
WHERE project_id = $2
  AND id = $3
  AND revision = $4
  AND status NOT IN ('PREPARING', 'BACKING_UP', 'BUILDING', 'STARTING', 'READINESS');

-- name: ObserveComposeStack :exec
UPDATE compose_stacks
SET status = $1, error = $2, results = $3, updated_at = $4
WHERE id = $5
  AND (
      status IN ('PREPARING', 'BACKING_UP', 'BUILDING', 'STARTING', 'READINESS', 'ROUTING')
      OR $1::text = 'STOPPED'
  );

-- name: ObserveComposeStackAtRevision :execrows
UPDATE compose_stacks
SET status = $1, error = $2, results = $3, updated_at = $4
WHERE id = $5
  AND revision = $6
  AND (
      status IN ('PREPARING', 'BACKING_UP', 'BUILDING', 'STARTING', 'READINESS', 'ROUTING')
      OR $1::text = 'STOPPED'
  );

-- name: RecoverInterruptedComposeStacks :exec
UPDATE compose_stacks
SET status = 'INTERRUPTED',
    error = 'Daemon restarted during deployment. Inspect service states before retrying; activation may be partial.',
    updated_at = $1
WHERE status IN ('PREPARING', 'BACKING_UP', 'BUILDING', 'STARTING', 'READINESS');
