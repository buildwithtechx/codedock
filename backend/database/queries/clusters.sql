-- name: GetClusterByID :one
SELECT id, project_id, organization_id, name, version, controls, nodes_json,
       encrypted_token, revision, status, error, updated_at
FROM clusters
WHERE id = $1;

-- name: ListClustersByProject :many
SELECT id, project_id, organization_id, name, version, controls, nodes_json,
       revision, status, error, updated_at
FROM clusters
WHERE project_id = $1
ORDER BY name;

-- name: CreateCluster :exec
INSERT INTO clusters (
    id, project_id, organization_id, name, version, controls,
    nodes_json, encrypted_token, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9
);

-- name: UpdateClusterReviewed :execrows
UPDATE clusters
SET status = 'REVIEWED',
    error = '',
    name = $1,
    version = $2,
    controls = $3,
    nodes_json = $4,
    revision = revision + 1,
    updated_at = $5
WHERE clusters.id = $6
  AND clusters.project_id = $7
  AND clusters.revision = $8
  AND NOT EXISTS (
      SELECT 1 FROM cluster_upgrade_journals
      WHERE cluster_upgrade_journals.cluster_id = clusters.id
  )
  AND NOT EXISTS (
      SELECT 1 FROM operations
      WHERE operations.target = $9 AND operations.status IN ('RUNNING', 'CANCELLING')
  );

-- name: ObserveCluster :exec
UPDATE clusters
SET status = $2,
    error = $3,
    updated_at = $4
WHERE id = $1;

-- name: RecoverApplyingClusters :exec
UPDATE clusters
SET status = 'INTERRUPTED',
    error = 'Daemon restarted during a cluster operation; inspect saved nodes before reviewing a retry.'
WHERE status = 'APPLYING';

-- name: GetClusterOrganizationID :one
SELECT organization_id
FROM clusters
WHERE id = $1 AND project_id = $2;

-- name: CreateClusterDatabase :exec
INSERT INTO cluster_databases (
    id, organization_id, cluster_id, project_id, name, engine, version,
    port, username, database_name, secret_encrypted, encrypted_config,
    status, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12,
    'REVIEWED', $13
);

-- name: GetClusterDatabaseByID :one
SELECT id, cluster_id, project_id, encrypted_config, status, error, updated_at
FROM cluster_databases
WHERE id = $1 AND encrypted_config <> '';

-- name: ListClusterDatabaseIDsByCluster :many
SELECT id
FROM cluster_databases
WHERE cluster_id = $1
ORDER BY updated_at DESC;

-- name: ListClusterDatabaseIDsByProject :many
SELECT id
FROM cluster_databases
WHERE project_id = $1
ORDER BY updated_at DESC;

-- name: ObserveClusterDatabase :execrows
UPDATE cluster_databases
SET status = $2,
    error = $3,
    updated_at = $4
WHERE id = $1;

-- name: DeleteClusterDatabase :execrows
DELETE FROM cluster_databases
WHERE id = $1;

-- name: RecoverApplyingClusterDatabases :exec
UPDATE cluster_databases
SET status = 'INTERRUPTED',
    error = 'Daemon restarted; review recovery to reconcile owned resources and retained storage'
WHERE status = 'APPLYING';

-- name: CreateRedisSnapshot :exec
INSERT INTO redis_snapshots (
    id, database_id, project_id, cluster_id, s3_destination_id,
    s3_key, size_bytes, status, error, created_at
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10
);

-- name: ListRedisSnapshotsByDatabase :many
SELECT id, database_id, project_id, cluster_id,
       COALESCE(s3_destination_id, '') AS s3_destination_id,
       s3_key, size_bytes, status, error, created_at
FROM redis_snapshots
WHERE database_id = $1
ORDER BY created_at DESC;

-- name: GetRedisSnapshotByID :one
SELECT id, database_id, project_id, cluster_id,
       COALESCE(s3_destination_id, '') AS s3_destination_id,
       s3_key, size_bytes, status, error, created_at
FROM redis_snapshots
WHERE id = $1;
