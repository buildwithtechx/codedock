-- Queries for internal/environments/repository_env.go.

-- name: GetEnvironment :one
SELECT id, project_id, name, is_default, created_at, updated_at
FROM environments
WHERE id = $1;

-- name: ListEnvironmentsByProject :many
SELECT id, project_id, name, is_default, created_at, updated_at
FROM environments
WHERE project_id = $1
ORDER BY is_default DESC, created_at ASC;

-- name: CreateEnvironment :exec
INSERT INTO environments (id, project_id, name, is_default, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: DeleteEnvironment :exec
DELETE FROM environments
WHERE id = $1;
