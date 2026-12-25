-- name: ListSecurityAppServicesByProject :many
SELECT id, name,
       COALESCE(runtime_version, '') AS runtime_version,
       COALESCE(build_image, '') AS build_image,
       COALESCE(runtime_image, '') AS runtime_image
FROM app_services
WHERE project_id = $1;

-- name: UpdateSecurityAppService :exec
UPDATE app_services
SET runtime_version = $2,
    build_image = $3,
    runtime_image = $4
WHERE id = $1;

-- name: TriggerSecurityRemediationDeployment :exec
INSERT INTO deployments (id, project_id, organization_id, service_id, status)
VALUES ($1, $2, $3, $4, 'PENDING');

-- name: GetSecurityProjectDeploymentContext :one
SELECT s.project_id, p.organization_id
FROM app_services s
JOIN projects p ON p.id = s.project_id
WHERE s.id = $1;

-- name: GetSecurityProjectLatestReadyDeploymentID :one
SELECT id
FROM deployments
WHERE project_id = $1 AND status IN ('READY', 'ACTIVE', 'SUCCESS')
ORDER BY created_at DESC
LIMIT 1;

-- name: GetSecurityProjectID :one
SELECT id
FROM projects
WHERE id = $1;

-- name: GetSecurityDeploymentID :one
SELECT id
FROM deployments
WHERE id = $1;

-- name: GetAdvisoryFeedBody :one
SELECT body, revision
FROM advisory_feed
WHERE id = $1;

-- name: GetAdvisoryFeedETag :one
SELECT etag, revision
FROM advisory_feed
WHERE id = $1;

-- name: UpsertAdvisoryFeed :exec
INSERT INTO advisory_feed (id, body, etag, revision, checked_at, next_check_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (id) DO UPDATE SET
    body = EXCLUDED.body,
    etag = EXCLUDED.etag,
    revision = EXCLUDED.revision,
    checked_at = EXCLUDED.checked_at,
    next_check_at = EXCLUDED.next_check_at,
    updated_at = EXCLUDED.updated_at;
