-- name: CreateDatabase :exec
INSERT INTO databases (
    id, project_id, environment_id, name, engine, version,
    username, encrypted_password, database_name, internal_host, port, external_port,
    internal_dns, external_dns, volume_path, container_id, status,
    custom_args, logical_replication, cpu_limit, memory_limit,
    created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12,
    $13, $14, $15, $16, $17,
    $18, $19, $20, $21,
    $22, $23
);

-- name: GetDatabaseByID :one
SELECT id, project_id, COALESCE(environment_id, '') AS environment_id, name, engine, version,
       username, encrypted_password, database_name, internal_host, port, external_port,
       COALESCE(internal_dns, '') AS internal_dns, COALESCE(external_dns, '') AS external_dns,
       COALESCE(volume_path, '') AS volume_path, COALESCE(container_id, '') AS container_id, status,
       COALESCE(custom_args, '') AS custom_args, COALESCE(logical_replication, FALSE) AS logical_replication,
       COALESCE(cpu_limit, 0) AS cpu_limit, COALESCE(memory_limit, 0) AS memory_limit,
       created_at, updated_at
FROM databases
WHERE id = $1;

-- name: ListDatabases :many
SELECT id, project_id, COALESCE(environment_id, '') AS environment_id, name, engine, version,
       username, encrypted_password, database_name, internal_host, port, external_port,
       COALESCE(internal_dns, '') AS internal_dns, COALESCE(external_dns, '') AS external_dns,
       COALESCE(volume_path, '') AS volume_path, COALESCE(container_id, '') AS container_id, status,
       COALESCE(custom_args, '') AS custom_args, COALESCE(logical_replication, FALSE) AS logical_replication,
       COALESCE(cpu_limit, 0) AS cpu_limit, COALESCE(memory_limit, 0) AS memory_limit,
       created_at, updated_at
FROM databases
WHERE ($1::text = '' OR name ILIKE $2::text OR engine ILIKE $2::text OR database_name ILIKE $2::text OR internal_dns ILIKE $2::text OR external_dns ILIKE $2::text)
ORDER BY created_at DESC;

-- name: ListDatabasesByProject :many
SELECT id, project_id, COALESCE(environment_id, '') AS environment_id, name, engine, version,
       username, encrypted_password, database_name, internal_host, port, external_port,
       COALESCE(internal_dns, '') AS internal_dns, COALESCE(external_dns, '') AS external_dns,
       COALESCE(volume_path, '') AS volume_path, COALESCE(container_id, '') AS container_id, status,
       COALESCE(custom_args, '') AS custom_args, COALESCE(logical_replication, FALSE) AS logical_replication,
       COALESCE(cpu_limit, 0) AS cpu_limit, COALESCE(memory_limit, 0) AS memory_limit,
       created_at, updated_at
FROM databases
WHERE project_id = $1
ORDER BY created_at DESC;

-- name: UpdateDatabase :exec
UPDATE databases
SET name = $2,
    version = $3,
    username = $4,
    encrypted_password = $5,
    database_name = $6,
    internal_host = $7,
    port = $8,
    external_port = $9,
    internal_dns = $10,
    external_dns = $11,
    volume_path = $12,
    container_id = $13,
    status = $14,
    custom_args = $15,
    logical_replication = $16,
    cpu_limit = $17,
    memory_limit = $18,
    updated_at = $19
WHERE id = $1;

-- name: UpdateDatabaseStatus :exec
UPDATE databases
SET status = $2,
    container_id = $3,
    updated_at = $4
WHERE id = $1;

-- name: DeleteDatabase :exec
DELETE FROM databases
WHERE id = $1;

-- name: GetMaxDatabasePort :one
SELECT COALESCE(MAX(port), 0)::int AS max_port
FROM databases;

-- name: CountDatabaseProjectByID :one
SELECT COUNT(*)
FROM projects
WHERE id = $1;

-- name: CountAcceptedProjectMember :one
SELECT COUNT(*)
FROM projects p
INNER JOIN organization_members om ON p.organization_id = om.organization_id
WHERE p.id = $1
  AND om.user_id = $2
  AND om.status = 'accepted';

-- name: GetDatabaseCustomDNSResolvers :one
SELECT COALESCE(custom_dns_resolvers, '') AS custom_dns_resolvers
FROM server_settings
WHERE id = 'default';

-- name: InsertDatabaseAuditLog :exec
INSERT INTO audit_logs (id, user_id, action, resource, ip_address, details, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);
