-- Servers (internal/servers/repository.go)

-- name: CreateServer :exec
INSERT INTO servers (
    id, user_id, name, ip_address, is_local,
    ssh_host, ssh_port, ssh_user, ssh_auth_method,
    ssh_key, ssh_private_key, ssh_password, ssh_transport, ssh_jump_host,
    status, provider, external_id, region, server_type, worker_token,
    last_seen_at, metrics, build_cache_budget_bytes, created_at, updated_at
)
VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9,
    $10, $11, $12, $13, $14,
    $15, $16, $17, $18, $19, $20,
    $21, $22, $23, $24, $25
);

-- name: UpdateServer :exec
UPDATE servers
SET name = $1,
    ip_address = $2,
    is_local = $3,
    ssh_host = $4,
    ssh_port = $5,
    ssh_user = $6,
    ssh_auth_method = $7,
    ssh_key = $8,
    ssh_private_key = $9,
    ssh_password = $10,
    ssh_transport = $11,
    ssh_jump_host = $12,
    status = $13,
    provider = $14,
    external_id = $15,
    region = $16,
    server_type = $17,
    build_cache_budget_bytes = $18,
    updated_at = $19
WHERE id = $20;

-- name: GetServerByID :one
SELECT id,
       user_id,
       name,
       ip_address,
       COALESCE(is_local, FALSE) AS is_local,
       COALESCE(ssh_host, '') AS ssh_host,
       COALESCE(ssh_port, 22) AS ssh_port,
       COALESCE(ssh_user, 'root') AS ssh_user,
       COALESCE(ssh_auth_method, 'key') AS ssh_auth_method,
       COALESCE(ssh_key, '') AS ssh_key,
       COALESCE(ssh_private_key, '') AS ssh_private_key,
       COALESCE(ssh_password, '') AS ssh_password,
       COALESCE(ssh_transport, 'direct') AS ssh_transport,
       COALESCE(ssh_jump_host, '') AS ssh_jump_host,
       status,
       COALESCE(provider, '') AS provider,
       COALESCE(external_id, '') AS external_id,
       COALESCE(region, '') AS region,
       COALESCE(server_type, '') AS server_type,
       worker_token,
       last_seen_at,
       metrics,
       build_cache_budget_bytes,
       created_at,
       updated_at
FROM servers
WHERE id = $1;

-- name: GetServerByWorkerToken :one
SELECT id,
       user_id,
       name,
       ip_address,
       COALESCE(is_local, FALSE) AS is_local,
       COALESCE(ssh_host, '') AS ssh_host,
       COALESCE(ssh_port, 22) AS ssh_port,
       COALESCE(ssh_user, 'root') AS ssh_user,
       COALESCE(ssh_auth_method, 'key') AS ssh_auth_method,
       COALESCE(ssh_key, '') AS ssh_key,
       COALESCE(ssh_private_key, '') AS ssh_private_key,
       COALESCE(ssh_password, '') AS ssh_password,
       COALESCE(ssh_transport, 'direct') AS ssh_transport,
       COALESCE(ssh_jump_host, '') AS ssh_jump_host,
       status,
       COALESCE(provider, '') AS provider,
       COALESCE(external_id, '') AS external_id,
       COALESCE(region, '') AS region,
       COALESCE(server_type, '') AS server_type,
       worker_token,
       last_seen_at,
       metrics,
       build_cache_budget_bytes,
       created_at,
       updated_at
FROM servers
WHERE worker_token = $1;

-- name: ListServersByUser :many
SELECT id,
       user_id,
       name,
       ip_address,
       COALESCE(is_local, FALSE) AS is_local,
       COALESCE(ssh_host, '') AS ssh_host,
       COALESCE(ssh_port, 22) AS ssh_port,
       COALESCE(ssh_user, 'root') AS ssh_user,
       COALESCE(ssh_auth_method, 'key') AS ssh_auth_method,
       COALESCE(ssh_key, '') AS ssh_key,
       COALESCE(ssh_private_key, '') AS ssh_private_key,
       COALESCE(ssh_password, '') AS ssh_password,
       COALESCE(ssh_transport, 'direct') AS ssh_transport,
       COALESCE(ssh_jump_host, '') AS ssh_jump_host,
       status,
       COALESCE(provider, '') AS provider,
       COALESCE(external_id, '') AS external_id,
       COALESCE(region, '') AS region,
       COALESCE(server_type, '') AS server_type,
       worker_token,
       last_seen_at,
       metrics,
       build_cache_budget_bytes,
       created_at,
       updated_at
FROM servers
WHERE (user_id = $1 OR (user_id = 'system' AND is_local = TRUE))
  AND ($2::text = '' OR name ILIKE $3 OR ssh_host ILIKE $3)
ORDER BY created_at DESC;

-- name: SearchServerIDsByName :many
SELECT id
FROM servers
WHERE name ILIKE $1 OR ssh_host ILIKE $1
LIMIT $2;

-- name: UpdateServerStatus :exec
UPDATE servers
SET status = $1,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $2;

-- name: UpdateServerMetrics :exec
UPDATE servers
SET metrics = $1,
    last_seen_at = CURRENT_TIMESTAMP,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $2;

-- name: DeleteServer :exec
DELETE FROM servers
WHERE id = $1;

-- Managed Servers & Providers (internal/servers/managed/repository.go)

-- name: CreateManagedCredential :exec
INSERT INTO managed_providers (id, organization_id, provider, label, encrypted_token, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- name: GetManagedCredentialByID :one
SELECT id, organization_id, provider, label, encrypted_token, created_at, updated_at
FROM managed_providers
WHERE id = $1;

-- name: ListManagedCredentialsByOrg :many
SELECT id, organization_id, provider, label, encrypted_token, created_at, updated_at
FROM managed_providers
WHERE organization_id = $1
ORDER BY created_at DESC;

-- name: CountManagedServersByCredential :one
SELECT COUNT(*)
FROM managed_servers
WHERE credential_id = $1;

-- name: DeleteManagedCredential :exec
DELETE FROM managed_providers
WHERE id = $1;

-- name: GetManagedQuotaByOrg :one
SELECT max_servers, max_memory_gb, updated_at
FROM managed_quotas
WHERE organization_id = $1;

-- name: UpsertManagedQuota :exec
INSERT INTO managed_quotas (organization_id, max_servers, max_memory_gb, updated_at)
VALUES ($1, $2, $3, CURRENT_TIMESTAMP)
ON CONFLICT (organization_id) DO UPDATE SET
    max_servers = EXCLUDED.max_servers,
    max_memory_gb = EXCLUDED.max_memory_gb,
    updated_at = CURRENT_TIMESTAMP;

-- name: UpsertManagedServerLink :exec
INSERT INTO managed_servers (server_id, organization_id, credential_id, ssh_key_name, created_at, updated_at)
VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (server_id) DO UPDATE SET
    credential_id = EXCLUDED.credential_id,
    ssh_key_name = EXCLUDED.ssh_key_name,
    updated_at = CURRENT_TIMESTAMP;

-- name: GetManagedServerLink :one
SELECT server_id, organization_id, credential_id, ssh_key_name, created_at, updated_at
FROM managed_servers
WHERE server_id = $1;

-- name: DeleteManagedServerLink :exec
DELETE FROM managed_servers
WHERE server_id = $1;

-- name: ListManagedServerIDsByOrg :many
SELECT server_id
FROM managed_servers
WHERE organization_id = $1;

-- name: ListManagedProvisioningServerIDs :many
SELECT m.server_id
FROM managed_servers m
JOIN servers s ON s.id = m.server_id
WHERE s.status = $1;

-- Takeover Runs (internal/servers/takeover/repository.go)

-- name: CreateTakeoverRun :exec
INSERT INTO takeover_runs (
    id, user_id, source_host, source_platform, status,
    discovered_json, adopted_project_ids, error, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: GetTakeoverRunByID :one
SELECT id, user_id, source_host, source_platform, status, discovered_json, adopted_project_ids, error, created_at, updated_at
FROM takeover_runs
WHERE id = $1;

-- name: UpdateTakeoverRunStatus :exec
UPDATE takeover_runs
SET status = $1,
    error = $2,
    updated_at = $3
WHERE id = $4;

-- name: UpdateTakeoverRunDiscovered :exec
UPDATE takeover_runs
SET discovered_json = $1,
    updated_at = $2
WHERE id = $3;

-- name: UpdateTakeoverRunAdopted :exec
UPDATE takeover_runs
SET adopted_project_ids = $1,
    updated_at = $2
WHERE id = $3;

-- name: ListTakeoverRunsByUser :many
SELECT id, user_id, source_host, source_platform, status, discovered_json, adopted_project_ids, error, created_at, updated_at
FROM takeover_runs
WHERE user_id = $1
ORDER BY created_at DESC;
