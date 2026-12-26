-- Queries for internal/projects/repository.go, internal/projects/repository_env.go,
-- internal/projects/repository_settings.go, internal/projects/canvas/repository.go,
-- and internal/projects/canvas/repository_topology.go.

-- name: CountProjectsWithoutOrganization :one
SELECT COUNT(*)
FROM projects
WHERE organization_id IS NULL
  AND ($1::text = '' OR name ILIKE $2::text OR slug ILIKE $2::text OR description ILIKE $2::text);

-- name: ListProjectsWithoutOrganization :many
SELECT
    id,
    COALESCE(organization_id, '') AS organization_id,
    COALESCE(server_id, '') AS server_id,
    name,
    COALESCE(slug, '') AS slug,
    COALESCE(description, '') AS description,
    COALESCE(is_app, FALSE) AS is_app,
    COALESCE(app_template_id, '') AS app_template_id,
    COALESCE(local_path, '') AS local_path,
    COALESCE(git_provider, 'github') AS git_provider,
    COALESCE(git_owner, '') AS git_owner,
    COALESCE(git_repo, '') AS git_repo,
    COALESCE(git_branch, 'main') AS git_branch,
    COALESCE(git_url, '') AS git_url,
    COALESCE(status, 'ready') AS status,
    COALESCE(default_rollback_strategy, 'snapshot') AS default_rollback_strategy,
    rollback_window,
    snapshot_size_bytes,
    capacity_measured_at,
    created_at,
    updated_at
FROM projects
WHERE organization_id IS NULL
  AND ($1::text = '' OR name ILIKE $2::text OR slug ILIKE $2::text OR description ILIKE $2::text)
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountProjectsByOrganization :one
SELECT COUNT(*)
FROM projects
WHERE organization_id = $1
  AND ($2::text = '' OR name ILIKE $3::text OR slug ILIKE $3::text OR description ILIKE $3::text);

-- name: ListProjectsByOrganization :many
SELECT
    id,
    COALESCE(organization_id, '') AS organization_id,
    COALESCE(server_id, '') AS server_id,
    name,
    COALESCE(slug, '') AS slug,
    COALESCE(description, '') AS description,
    COALESCE(is_app, FALSE) AS is_app,
    COALESCE(app_template_id, '') AS app_template_id,
    COALESCE(local_path, '') AS local_path,
    COALESCE(git_provider, 'github') AS git_provider,
    COALESCE(git_owner, '') AS git_owner,
    COALESCE(git_repo, '') AS git_repo,
    COALESCE(git_branch, 'main') AS git_branch,
    COALESCE(git_url, '') AS git_url,
    COALESCE(status, 'ready') AS status,
    COALESCE(default_rollback_strategy, 'snapshot') AS default_rollback_strategy,
    rollback_window,
    snapshot_size_bytes,
    capacity_measured_at,
    created_at,
    updated_at
FROM projects
WHERE organization_id = $1
  AND ($2::text = '' OR name ILIKE $3::text OR slug ILIKE $3::text OR description ILIKE $3::text)
ORDER BY created_at DESC
LIMIT $4 OFFSET $5;

-- name: CountAllProjects :one
SELECT COUNT(*)
FROM projects
WHERE ($1::text = '' OR name ILIKE $2::text OR slug ILIKE $2::text OR description ILIKE $2::text);

-- name: ListAllProjects :many
SELECT
    id,
    COALESCE(organization_id, '') AS organization_id,
    COALESCE(server_id, '') AS server_id,
    name,
    COALESCE(slug, '') AS slug,
    COALESCE(description, '') AS description,
    COALESCE(is_app, FALSE) AS is_app,
    COALESCE(app_template_id, '') AS app_template_id,
    COALESCE(local_path, '') AS local_path,
    COALESCE(git_provider, 'github') AS git_provider,
    COALESCE(git_owner, '') AS git_owner,
    COALESCE(git_repo, '') AS git_repo,
    COALESCE(git_branch, 'main') AS git_branch,
    COALESCE(git_url, '') AS git_url,
    COALESCE(status, 'ready') AS status,
    COALESCE(default_rollback_strategy, 'snapshot') AS default_rollback_strategy,
    rollback_window,
    snapshot_size_bytes,
    capacity_measured_at,
    created_at,
    updated_at
FROM projects
WHERE ($1::text = '' OR name ILIKE $2::text OR slug ILIKE $2::text OR description ILIKE $2::text)
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: CountProjectsByUser :one
SELECT COUNT(p.id)
FROM projects p
INNER JOIN organization_members om ON p.organization_id = om.organization_id
WHERE om.user_id = $1;

-- name: SearchProjectIDsByName :many
SELECT id
FROM projects
WHERE name ILIKE $1::text OR slug ILIKE $1::text
LIMIT $2;

-- name: GetProject :one
SELECT
    id,
    COALESCE(organization_id, '') AS organization_id,
    COALESCE(server_id, '') AS server_id,
    name,
    COALESCE(slug, '') AS slug,
    COALESCE(description, '') AS description,
    COALESCE(is_app, FALSE) AS is_app,
    COALESCE(app_template_id, '') AS app_template_id,
    COALESCE(local_path, '') AS local_path,
    COALESCE(git_provider, 'github') AS git_provider,
    COALESCE(git_owner, '') AS git_owner,
    COALESCE(git_repo, '') AS git_repo,
    COALESCE(git_branch, 'main') AS git_branch,
    COALESCE(git_url, '') AS git_url,
    COALESCE(status, 'ready') AS status,
    COALESCE(default_rollback_strategy, 'snapshot') AS default_rollback_strategy,
    rollback_window,
    snapshot_size_bytes,
    capacity_measured_at,
    created_at,
    updated_at
FROM projects
WHERE id = $1;

-- name: GetProjectWithoutOrganization :one
SELECT
    id,
    COALESCE(organization_id, '') AS organization_id,
    COALESCE(server_id, '') AS server_id,
    name,
    COALESCE(slug, '') AS slug,
    COALESCE(description, '') AS description,
    COALESCE(is_app, FALSE) AS is_app,
    COALESCE(app_template_id, '') AS app_template_id,
    COALESCE(local_path, '') AS local_path,
    COALESCE(git_provider, 'github') AS git_provider,
    COALESCE(git_owner, '') AS git_owner,
    COALESCE(git_repo, '') AS git_repo,
    COALESCE(git_branch, 'main') AS git_branch,
    COALESCE(git_url, '') AS git_url,
    COALESCE(status, 'ready') AS status,
    COALESCE(default_rollback_strategy, 'snapshot') AS default_rollback_strategy,
    rollback_window,
    snapshot_size_bytes,
    capacity_measured_at,
    created_at,
    updated_at
FROM projects
WHERE id = $1 AND organization_id IS NULL;

-- name: GetProjectByOrganization :one
SELECT
    id,
    COALESCE(organization_id, '') AS organization_id,
    COALESCE(server_id, '') AS server_id,
    name,
    COALESCE(slug, '') AS slug,
    COALESCE(description, '') AS description,
    COALESCE(is_app, FALSE) AS is_app,
    COALESCE(app_template_id, '') AS app_template_id,
    COALESCE(local_path, '') AS local_path,
    COALESCE(git_provider, 'github') AS git_provider,
    COALESCE(git_owner, '') AS git_owner,
    COALESCE(git_repo, '') AS git_repo,
    COALESCE(git_branch, 'main') AS git_branch,
    COALESCE(git_url, '') AS git_url,
    COALESCE(status, 'ready') AS status,
    COALESCE(default_rollback_strategy, 'snapshot') AS default_rollback_strategy,
    rollback_window,
    snapshot_size_bytes,
    capacity_measured_at,
    created_at,
    updated_at
FROM projects
WHERE id = $1 AND organization_id = $2;

-- name: GetFallbackOrganizationID :one
SELECT id
FROM organizations
ORDER BY created_at ASC
LIMIT 1;

-- name: CreateProject :exec
INSERT INTO projects (
    id, organization_id, server_id, name, slug, description,
    is_app, app_template_id,
    local_path, git_provider, git_owner, git_repo, git_branch, git_url,
    status, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17);

-- name: CreateProjectDefaultEnvironment :exec
INSERT INTO environments (id, project_id, name, is_default, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: SetProjectServer :exec
UPDATE projects
SET server_id = $1, updated_at = CURRENT_TIMESTAMP
WHERE id = $2;

-- name: DeleteProject :exec
DELETE FROM projects
WHERE id = $1;

-- name: UpdateProjectRollbackSettings :exec
UPDATE projects
SET default_rollback_strategy = $1, rollback_window = $2, updated_at = $3
WHERE id = $4;

-- name: UpdateProjectRollbackStrategyClearWindow :exec
UPDATE projects
SET default_rollback_strategy = $1, rollback_window = NULL, updated_at = $2
WHERE id = $3;

-- name: UpdateProjectRollbackWindow :exec
UPDATE projects
SET rollback_window = $1, updated_at = $2
WHERE id = $3;

-- name: ClearProjectRollbackWindow :exec
UPDATE projects
SET rollback_window = NULL, updated_at = $1
WHERE id = $2;

-- name: UpdateProjectCapacityMeasurement :exec
UPDATE projects
SET snapshot_size_bytes = $1, capacity_measured_at = $2, updated_at = $3
WHERE id = $4;

-- Project environment variables (internal/projects/repository_env.go)

-- name: GetProjectDefaultEnvironmentID :one
SELECT id
FROM environments
WHERE project_id = $1
ORDER BY is_default DESC, created_at ASC
LIMIT 1;

-- name: ListProjectEnvVarsForEnvironment :many
SELECT key, encrypted_value
FROM env_vars
WHERE project_id = $1 AND environment_id = $2 AND service_id IS NULL;

-- name: UpsertProjectEnvVarForEnvironment :exec
INSERT INTO env_vars (id, project_id, environment_id, service_id, key, encrypted_value, created_at, updated_at)
VALUES ($1, $2, $3, NULL, $4, $5, $6, $7)
ON CONFLICT (project_id, environment_id, key) WHERE service_id IS NULL
DO UPDATE SET encrypted_value = EXCLUDED.encrypted_value, updated_at = EXCLUDED.updated_at;

-- name: ListLegacyPlaintextEnvVars :many
SELECT id, encrypted_value
FROM env_vars
WHERE encrypted_value LIKE $1::text;

-- name: UpdateEnvVarEncryptedValue :exec
UPDATE env_vars
SET encrypted_value = $1, updated_at = $2
WHERE id = $3;

-- Project settings / tokens (internal/projects/repository_settings.go)

-- name: CreateProjectToken :exec
INSERT INTO project_tokens (id, project_id, environment_id, name, token_prefix, token_hash, scopes, ip_allowlist, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: ListProjectTokensByProject :many
SELECT id, project_id, environment_id, name, token_prefix, scopes, ip_allowlist, expires_at, created_at
FROM project_tokens
WHERE project_id = $1
ORDER BY created_at DESC;

-- name: DeleteProjectToken :execrows
DELETE FROM project_tokens
WHERE id = $1 AND project_id = $2;

-- name: GetProjectTokenByHash :one
SELECT id, project_id, environment_id, name, token_prefix, scopes, ip_allowlist, expires_at, created_at
FROM project_tokens
WHERE token_hash = $1;

-- name: UpdateProjectTokenLastUsed :exec
UPDATE project_tokens
SET last_used_at = $1
WHERE id = $2;

-- Project members (internal/projects/repository_settings.go)

-- name: ListProjectMembers :many
SELECT id, project_id, user_id, email, permission, status, invited_at, accepted_at
FROM project_members
WHERE project_id = $1
ORDER BY invited_at ASC;

-- name: GetProjectMemberByEmail :one
SELECT id, project_id, user_id, email, permission, status, invited_at, accepted_at
FROM project_members
WHERE project_id = $1 AND lower(email) = lower($2)
LIMIT 1;

-- name: FindUserIDByEmail :one
SELECT id
FROM users
WHERE lower(email) = lower($1)
LIMIT 1;

-- name: UpsertProjectMember :one
INSERT INTO project_members (id, project_id, user_id, email, permission, status, invited_at, accepted_at)
VALUES ($1, $2, $3, lower($4), $5, $6, $7, $8)
ON CONFLICT (project_id, lower(email))
DO UPDATE SET
    user_id = COALESCE(project_members.user_id, EXCLUDED.user_id),
    permission = EXCLUDED.permission,
    status = CASE
        WHEN project_members.user_id IS NULL AND EXCLUDED.user_id IS NOT NULL THEN EXCLUDED.status
        ELSE project_members.status
    END,
    accepted_at = CASE
        WHEN project_members.user_id IS NULL AND EXCLUDED.user_id IS NOT NULL THEN EXCLUDED.accepted_at
        ELSE project_members.accepted_at
    END
RETURNING id, project_id, user_id, email, permission, status, invited_at, accepted_at;

-- name: GetProjectMemberByUserID :one
SELECT id, project_id, user_id, email, permission, status, invited_at, accepted_at
FROM project_members
WHERE project_id = $1 AND user_id = $2
LIMIT 1;

-- name: DeleteProjectMember :execrows
DELETE FROM project_members
WHERE project_id = $1 AND id = $2;

-- Canvas summary server targets (internal/projects/canvas/repository.go)

-- name: ListCanvasServerTargets :many
SELECT id, name, COALESCE(is_local, FALSE) AS is_local
FROM servers;

-- Canvas topology (internal/projects/canvas/repository_topology.go)

-- name: ListTopologyRevisionEntries :many
SELECT entries.value
FROM (
    SELECT 'app:' || a.id || ':' || a.updated_at::text || ':' || COALESCE(a.domain, '') AS value
    FROM app_services a
    WHERE a.environment_id = $1
    UNION ALL
    SELECT 'db:' || d.id || ':' || d.updated_at::text AS value
    FROM databases d
    WHERE d.environment_id = $1
    UNION ALL
    SELECT 'clusterdb:' || cd.id || ':' || cd.updated_at::text || ':' || cd.status AS value
    FROM cluster_databases cd
    WHERE cd.id IN (
        SELECT cd_inner.id
        FROM cluster_databases cd_inner
        WHERE cd_inner.project_id = (
            SELECT e.project_id
            FROM environments e
            WHERE e.id = $1
        )
    )
    UNION ALL
    SELECT 'var:' || v.id || ':' || v.key || ':' || v.updated_at::text AS value
    FROM env_vars v
    WHERE v.service_id IS NOT NULL AND v.environment_id = $1
    UNION ALL
    SELECT 'domain:' || dm.id || ':' || dm.hostname || ':' || COALESCE(dm.service_id, '') AS value
    FROM domains dm
    JOIN app_services a ON a.id = dm.service_id
    WHERE a.environment_id = $1
    UNION ALL
    SELECT 'dep:' || td.source || ':' || td.target AS value
    FROM topology_dependencies td
    WHERE td.environment_id = $1
) AS entries
ORDER BY entries.value;

-- name: ListTopologyDependenciesByEnvironment :many
SELECT source, target
FROM topology_dependencies
WHERE environment_id = $1;

-- name: ListTopologyEnvVarsByEnvironment :many
SELECT v.id, v.service_id, v.key, v.encrypted_value
FROM env_vars v
JOIN app_services a ON a.id = v.service_id
WHERE a.environment_id = $1;

-- name: ListTopologyDomainsByEnvironment :many
SELECT d.id, d.service_id, d.hostname
FROM domains d
JOIN app_services a ON a.id = d.service_id
WHERE a.environment_id = $1;

-- name: ListTopologyNodesByEnvironment :many
SELECT 'app-' || a.id AS node_id
FROM app_services a
WHERE a.environment_id = $1
UNION ALL
SELECT 'db-' || d.id AS node_id
FROM databases d
WHERE d.environment_id = $1
UNION ALL
SELECT 'clusterdb-' || cd.id AS node_id
FROM cluster_databases cd
JOIN environments e ON e.project_id = cd.project_id
WHERE e.id = $1;

-- name: DeleteTopologyDependenciesByEnvironment :exec
DELETE FROM topology_dependencies
WHERE environment_id = $1;

-- name: CreateTopologyDependency :exec
INSERT INTO topology_dependencies (environment_id, source, target)
VALUES ($1, $2, $3);
