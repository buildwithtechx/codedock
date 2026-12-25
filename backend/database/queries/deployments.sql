-- Deployments (internal/deployments/repository_deployment.go)

-- name: GetProjectOrganizationIDForDeployment :one
SELECT organization_id
FROM projects
WHERE id = $1;

-- name: CreateDeployment :exec
INSERT INTO deployments (
    id, service_id, organization_id, project_id, status, commit_hash,
    commit_message, branch, image_ref, "trigger", build_logs, container_id,
    resource_issue, created_at, updated_at, finished_at
)
VALUES (
    $1, NULLIF($2::text, ''), $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12,
    $13, $14, $15, $16
);

-- name: GetDeploymentByID :one
SELECT d.id,
       COALESCE(d.service_id, '') AS service_id,
       d.organization_id,
       COALESCE(s.environment_id, '') AS environment_id,
       d.project_id,
       d.status,
       d.commit_hash,
       d.commit_message,
       d.branch,
       d."trigger",
       COALESCE(d.image_ref, '') AS image_ref,
       d.build_logs,
       d.container_id,
       COALESCE(d.resource_issue, '') AS resource_issue,
       COALESCE(d.restart_loop, '') AS restart_loop,
       d.artifact_retained_at,
       COALESCE(d.pinned, FALSE) AS pinned,
       d.created_at,
       d.updated_at,
       d.finished_at
FROM deployments d
LEFT JOIN app_services s ON s.id = d.service_id
WHERE d.id = $1;

-- name: GetDeploymentByIDForUser :one
SELECT d.id,
       COALESCE(d.service_id, '') AS service_id,
       d.organization_id,
       COALESCE(s.environment_id, '') AS environment_id,
       d.project_id,
       d.status,
       d.commit_hash,
       d.commit_message,
       d.branch,
       d."trigger",
       COALESCE(d.image_ref, '') AS image_ref,
       d.build_logs,
       d.container_id,
       COALESCE(d.resource_issue, '') AS resource_issue,
       COALESCE(d.restart_loop, '') AS restart_loop,
       d.artifact_retained_at,
       COALESCE(d.pinned, FALSE) AS pinned,
       d.created_at,
       d.updated_at,
       d.finished_at
FROM deployments d
LEFT JOIN app_services s ON s.id = d.service_id
JOIN projects p ON p.id = d.project_id
LEFT JOIN organization_members om
  ON om.organization_id = COALESCE(NULLIF(d.organization_id, ''), p.organization_id)
 AND om.user_id = $2
 AND om.status IN ('active', 'accepted')
WHERE d.id = $1
  AND (sqlc.arg(is_admin)::boolean OR om.id IS NOT NULL);

-- name: CountDeploymentsByService :one
SELECT COUNT(*)
FROM deployments
WHERE service_id = $1;

-- name: ListDeploymentsByService :many
SELECT d.id,
       COALESCE(d.service_id, '') AS service_id,
       d.organization_id,
       COALESCE(s.environment_id, '') AS environment_id,
       d.project_id,
       d.status,
       d.commit_hash,
       d.commit_message,
       d.branch,
       d."trigger",
       COALESCE(d.image_ref, '') AS image_ref,
       d.build_logs,
       d.container_id,
       COALESCE(d.resource_issue, '') AS resource_issue,
       COALESCE(d.restart_loop, '') AS restart_loop,
       d.artifact_retained_at,
       COALESCE(d.pinned, FALSE) AS pinned,
       d.created_at,
       d.updated_at,
       d.finished_at
FROM deployments d
LEFT JOIN app_services s ON s.id = d.service_id
WHERE d.service_id = $1
ORDER BY d.created_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdateDeployment :exec
UPDATE deployments
SET status = $1,
    commit_hash = $2,
    commit_message = $3,
    branch = $4,
    image_ref = $5,
    "trigger" = $6,
    build_logs = $7,
    container_id = $8,
    resource_issue = $9,
    updated_at = $10,
    finished_at = $11
WHERE id = $12;

-- name: UpdateDeploymentStatus :exec
UPDATE deployments
SET status = $1,
    build_logs = $2,
    container_id = $3,
    resource_issue = $4,
    updated_at = $5,
    finished_at = COALESCE($6, finished_at)
WHERE id = $7;

-- name: SetDeploymentPinned :exec
UPDATE deployments
SET pinned = $1,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $2;

-- name: ToggleDeploymentPinned :one
UPDATE deployments
SET pinned = NOT COALESCE(pinned, FALSE),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING pinned;

-- Registries (internal/deployments/repository_registry.go)

-- name: CreateRegistry :exec
INSERT INTO registries (id, project_id, name, registry_url, username, password_token, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ListRegistriesByProject :many
SELECT id, project_id, name, registry_url, username, password_token, created_at, updated_at
FROM registries
WHERE project_id = $1
ORDER BY created_at DESC;

-- name: GetRegistryByID :one
SELECT id, project_id, name, registry_url, username, password_token, created_at, updated_at
FROM registries
WHERE id = $1;

-- name: DeleteRegistry :execrows
DELETE FROM registries
WHERE id = $1 AND project_id = $2;
