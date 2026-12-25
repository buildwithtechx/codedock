-- name: CreateBackupConfig :exec
INSERT INTO backup_configs (
    owner_id, project_id, pre_deployment, id, database_id, service_id, volume_name,
    s3_destination_id, sftp_destination_id, parent_batch_id, name, description,
    db_user, db_password, backup_enabled, s3_enabled, sftp_enabled, incremental,
    disable_local, quiesce_command, unquiesce_command, custom_backup_command,
    custom_restore_command, file_source_path, schedule, timezone, timeout,
    retention_days, max_backups, max_storage_gb, status, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12,
    $13, $14, $15, $16, $17, $18,
    $19, $20, $21, $22,
    $23, $24, $25, $26, $27,
    $28, $29, $30, $31, $32, $33
);

-- name: UpdateBackupConfig :execrows
UPDATE backup_configs
SET name = $1,
    description = $2,
    db_user = $3,
    db_password = CASE WHEN $4::text = '********' THEN db_password ELSE $4::text END,
    backup_enabled = $5,
    s3_enabled = $6,
    sftp_enabled = $7,
    incremental = $8,
    disable_local = $9,
    quiesce_command = $10,
    unquiesce_command = $11,
    custom_backup_command = $12,
    custom_restore_command = $13,
    file_source_path = $14,
    schedule = $15,
    timezone = $16,
    timeout = $17,
    retention_days = $18,
    max_backups = $19,
    max_storage_gb = $20,
    status = $21,
    updated_at = $22,
    s3_destination_id = $23,
    sftp_destination_id = $24,
    pre_deployment = $25,
    owner_id = $26
WHERE id = $27;

-- name: GetBackupConfigByID :one
SELECT id, COALESCE(database_id, '') AS database_id, COALESCE(service_id, '') AS service_id,
       COALESCE(volume_name, '') AS volume_name, COALESCE(s3_destination_id, '') AS s3_destination_id,
       COALESCE(sftp_destination_id, '') AS sftp_destination_id, COALESCE(parent_batch_id, '') AS parent_batch_id,
       name, COALESCE(description, '') AS description, COALESCE(db_user, '') AS db_user,
       COALESCE(db_password, '') AS db_password, backup_enabled, s3_enabled,
       COALESCE(sftp_enabled, FALSE) AS sftp_enabled, COALESCE(incremental, FALSE) AS incremental,
       disable_local, COALESCE(quiesce_command, '') AS quiesce_command,
       COALESCE(unquiesce_command, '') AS unquiesce_command,
       COALESCE(custom_backup_command, '') AS custom_backup_command,
       COALESCE(custom_restore_command, '') AS custom_restore_command,
       COALESCE(file_source_path, '') AS file_source_path, schedule,
       COALESCE(timezone, 'UTC') AS timezone, timeout, retention_days, max_backups,
       max_storage_gb, status, created_at, updated_at, pre_deployment,
       COALESCE(owner_id, '') AS owner_id, COALESCE(project_id, '') AS project_id
FROM backup_configs
WHERE id = $1;

-- name: GetBackupConfigByDatabaseID :one
SELECT id, COALESCE(database_id, '') AS database_id, COALESCE(service_id, '') AS service_id,
       COALESCE(volume_name, '') AS volume_name, COALESCE(s3_destination_id, '') AS s3_destination_id,
       COALESCE(sftp_destination_id, '') AS sftp_destination_id, COALESCE(parent_batch_id, '') AS parent_batch_id,
       name, COALESCE(description, '') AS description, COALESCE(db_user, '') AS db_user,
       COALESCE(db_password, '') AS db_password, backup_enabled, s3_enabled,
       COALESCE(sftp_enabled, FALSE) AS sftp_enabled, COALESCE(incremental, FALSE) AS incremental,
       disable_local, COALESCE(quiesce_command, '') AS quiesce_command,
       COALESCE(unquiesce_command, '') AS unquiesce_command,
       COALESCE(custom_backup_command, '') AS custom_backup_command,
       COALESCE(custom_restore_command, '') AS custom_restore_command,
       COALESCE(file_source_path, '') AS file_source_path, schedule,
       COALESCE(timezone, 'UTC') AS timezone, timeout, retention_days, max_backups,
       max_storage_gb, status, created_at, updated_at, pre_deployment,
       COALESCE(owner_id, '') AS owner_id, COALESCE(project_id, '') AS project_id
FROM backup_configs
WHERE database_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: ListBackupConfigs :many
SELECT id, COALESCE(database_id, '') AS database_id, COALESCE(service_id, '') AS service_id,
       COALESCE(volume_name, '') AS volume_name, COALESCE(s3_destination_id, '') AS s3_destination_id,
       COALESCE(sftp_destination_id, '') AS sftp_destination_id, COALESCE(parent_batch_id, '') AS parent_batch_id,
       name, COALESCE(description, '') AS description, COALESCE(db_user, '') AS db_user,
       COALESCE(db_password, '') AS db_password, backup_enabled, s3_enabled,
       COALESCE(sftp_enabled, FALSE) AS sftp_enabled, COALESCE(incremental, FALSE) AS incremental,
       disable_local, COALESCE(quiesce_command, '') AS quiesce_command,
       COALESCE(unquiesce_command, '') AS unquiesce_command,
       COALESCE(custom_backup_command, '') AS custom_backup_command,
       COALESCE(custom_restore_command, '') AS custom_restore_command,
       COALESCE(file_source_path, '') AS file_source_path, schedule,
       COALESCE(timezone, 'UTC') AS timezone, timeout, retention_days, max_backups,
       max_storage_gb, status, created_at, updated_at, pre_deployment,
       COALESCE(owner_id, '') AS owner_id, COALESCE(project_id, '') AS project_id
FROM backup_configs
ORDER BY created_at DESC;

-- name: ListActiveBackupConfigs :many
SELECT id, COALESCE(database_id, '') AS database_id, COALESCE(service_id, '') AS service_id,
       COALESCE(volume_name, '') AS volume_name, COALESCE(s3_destination_id, '') AS s3_destination_id,
       COALESCE(sftp_destination_id, '') AS sftp_destination_id, COALESCE(parent_batch_id, '') AS parent_batch_id,
       name, COALESCE(description, '') AS description, COALESCE(db_user, '') AS db_user,
       COALESCE(db_password, '') AS db_password, backup_enabled, s3_enabled,
       COALESCE(sftp_enabled, FALSE) AS sftp_enabled, COALESCE(incremental, FALSE) AS incremental,
       disable_local, COALESCE(quiesce_command, '') AS quiesce_command,
       COALESCE(unquiesce_command, '') AS unquiesce_command,
       COALESCE(custom_backup_command, '') AS custom_backup_command,
       COALESCE(custom_restore_command, '') AS custom_restore_command,
       COALESCE(file_source_path, '') AS file_source_path, schedule,
       COALESCE(timezone, 'UTC') AS timezone, timeout, retention_days, max_backups,
       max_storage_gb, status, created_at, updated_at, pre_deployment,
       COALESCE(owner_id, '') AS owner_id, COALESCE(project_id, '') AS project_id
FROM backup_configs
WHERE status = 'active';

-- name: CountProtectedOrActiveBackupRecords :one
SELECT COUNT(*)
FROM backup_records
WHERE backup_config_id = $1
  AND (protected_until > $2 OR status IN ('expiring', 'running'));

-- name: DeleteBackupConfig :execrows
DELETE FROM backup_configs
WHERE backup_configs.id = $1
  AND NOT EXISTS (
      SELECT 1 FROM backup_records
      WHERE backup_records.backup_config_id = $1
        AND (backup_records.protected_until > $2 OR backup_records.status IN ('expiring', 'running'))
  );

-- name: CreateBackupPolicyBatch :exec
INSERT INTO backup_policy_batches (
    id, project_id, name, description, schedule, timezone, timeout, status, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
);

-- name: GetBackupPolicyBatchByID :one
SELECT id, project_id, name, COALESCE(description, '') AS description,
       schedule, COALESCE(timezone, 'UTC') AS timezone, timeout, status, created_at, updated_at
FROM backup_policy_batches
WHERE id = $1;

-- name: ListBackupPolicyBatchesByProject :many
SELECT id, project_id, name, COALESCE(description, '') AS description,
       schedule, COALESCE(timezone, 'UTC') AS timezone, timeout, status, created_at, updated_at
FROM backup_policy_batches
WHERE project_id = $1
ORDER BY name;

-- name: ListBackupBatchMembers :many
SELECT id, COALESCE(database_id, '') AS database_id, COALESCE(service_id, '') AS service_id,
       COALESCE(volume_name, '') AS volume_name, COALESCE(s3_destination_id, '') AS s3_destination_id,
       COALESCE(sftp_destination_id, '') AS sftp_destination_id, COALESCE(parent_batch_id, '') AS parent_batch_id,
       name, COALESCE(description, '') AS description, COALESCE(db_user, '') AS db_user,
       ''::text AS db_password, backup_enabled, s3_enabled,
       COALESCE(sftp_enabled, FALSE) AS sftp_enabled, COALESCE(incremental, FALSE) AS incremental,
       disable_local, COALESCE(quiesce_command, '') AS quiesce_command,
       COALESCE(unquiesce_command, '') AS unquiesce_command,
       COALESCE(custom_backup_command, '') AS custom_backup_command,
       COALESCE(custom_restore_command, '') AS custom_restore_command,
       COALESCE(file_source_path, '') AS file_source_path, schedule,
       COALESCE(timezone, 'UTC') AS timezone, timeout, retention_days, max_backups,
       max_storage_gb, status, created_at, updated_at, pre_deployment,
       COALESCE(owner_id, '') AS owner_id, COALESCE(project_id, '') AS project_id
FROM backup_configs
WHERE parent_batch_id = $1
ORDER BY name;

-- name: CreateSFTPDestination :exec
INSERT INTO sftp_destinations (
    id, organization_id, project_id, name, description, host, port,
    username, password, private_key, path_prefix, created_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12
);

-- name: GetSFTPDestinationByID :one
SELECT id, COALESCE(organization_id, '') AS organization_id,
       COALESCE(project_id, '') AS project_id, name,
       COALESCE(description, '') AS description, host, port, username,
       COALESCE(password, '') AS password, COALESCE(private_key, '') AS private_key,
       COALESCE(path_prefix, '') AS path_prefix, last_verified_at,
       COALESCE(last_verify_error, '') AS last_verify_error, created_at
FROM sftp_destinations
WHERE id = $1;

-- name: ListSFTPDestinationsByProject :many
SELECT id, COALESCE(organization_id, '') AS organization_id,
       COALESCE(project_id, '') AS project_id, name,
       COALESCE(description, '') AS description, host, port, username,
       ''::text AS password, ''::text AS private_key,
       COALESCE(path_prefix, '') AS path_prefix, last_verified_at,
       COALESCE(last_verify_error, '') AS last_verify_error, created_at
FROM sftp_destinations
WHERE project_id = $1
   OR organization_id IN (
       SELECT organization_id FROM projects WHERE id = $1
   )
ORDER BY name;

-- name: DeleteSFTPDestination :execrows
DELETE FROM sftp_destinations
WHERE sftp_destinations.id = $1
  AND NOT EXISTS (
      SELECT 1 FROM backup_configs
      WHERE backup_configs.sftp_destination_id = $1
  );

-- name: CreateBackupRecord :exec
INSERT INTO backup_records (
    id, backup_config_id, database_id, s3_destination_id, sftp_destination_id,
    parent_record_id, status, file_path, file_size_bytes, s3_url, sftp_url,
    logs, started_at, completed_at
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10, $11,
    $12, $13, $14
);

-- name: ListBackupRecordsByConfig :many
SELECT id, backup_config_id, COALESCE(database_id, '') AS database_id,
       COALESCE(s3_destination_id, '') AS s3_destination_id,
       COALESCE(sftp_destination_id, '') AS sftp_destination_id,
       COALESCE(parent_record_id, '') AS parent_record_id, status,
       COALESCE(file_path, '') AS file_path, file_size_bytes,
       COALESCE(s3_url, '') AS s3_url, COALESCE(sftp_url, '') AS sftp_url,
       COALESCE(logs, '') AS logs, started_at,
       COALESCE(completed_at::text, '') AS completed_at,
       protected_until, sha256, verified_at
FROM backup_records
WHERE backup_config_id = $1
ORDER BY started_at DESC;

-- name: ListBackupRecordsByDatabase :many
SELECT id, backup_config_id, COALESCE(database_id, '') AS database_id,
       COALESCE(s3_destination_id, '') AS s3_destination_id,
       COALESCE(sftp_destination_id, '') AS sftp_destination_id,
       COALESCE(parent_record_id, '') AS parent_record_id, status,
       COALESCE(file_path, '') AS file_path, file_size_bytes,
       COALESCE(s3_url, '') AS s3_url, COALESCE(sftp_url, '') AS sftp_url,
       COALESCE(logs, '') AS logs, started_at,
       COALESCE(completed_at::text, '') AS completed_at,
       protected_until, sha256, verified_at
FROM backup_records
WHERE database_id = $1
ORDER BY started_at DESC;

-- name: ListAllBackupRecords :many
SELECT id, backup_config_id, COALESCE(database_id, '') AS database_id,
       COALESCE(s3_destination_id, '') AS s3_destination_id,
       COALESCE(sftp_destination_id, '') AS sftp_destination_id,
       COALESCE(parent_record_id, '') AS parent_record_id, status,
       COALESCE(file_path, '') AS file_path, file_size_bytes,
       COALESCE(s3_url, '') AS s3_url, COALESCE(sftp_url, '') AS sftp_url,
       COALESCE(logs, '') AS logs, started_at,
       COALESCE(completed_at::text, '') AS completed_at,
       protected_until, sha256, verified_at
FROM backup_records
WHERE EXISTS (
    SELECT 1 FROM backup_configs
    WHERE backup_configs.id = backup_records.backup_config_id
)
ORDER BY started_at DESC
LIMIT $1;

-- name: GetBackupRecordByID :one
SELECT id, backup_config_id, COALESCE(database_id, '') AS database_id,
       COALESCE(s3_destination_id, '') AS s3_destination_id,
       COALESCE(sftp_destination_id, '') AS sftp_destination_id,
       COALESCE(parent_record_id, '') AS parent_record_id, status,
       COALESCE(file_path, '') AS file_path, file_size_bytes,
       COALESCE(s3_url, '') AS s3_url, COALESCE(sftp_url, '') AS sftp_url,
       COALESCE(logs, '') AS logs, started_at,
       COALESCE(completed_at::text, '') AS completed_at,
       protected_until, sha256, verified_at
FROM backup_records
WHERE id = $1;

-- name: UpdateBackupRecord :execrows
UPDATE backup_records
SET sha256 = $1,
    verified_at = $2,
    status = $3,
    file_path = $4,
    s3_url = $5,
    sftp_url = $6,
    s3_destination_id = $7,
    sftp_destination_id = $8,
    parent_record_id = $9,
    logs = $10,
    file_size_bytes = $11,
    completed_at = $12
WHERE id = $13
  AND (status != 'expiring' OR $3::text IN ('expired', 'failed'));

-- name: DeleteBackupRecord :execrows
DELETE FROM backup_records
WHERE id = $1
  AND protected_until <= $2
  AND status NOT IN ('running', 'completed');

-- name: ListBackupRecordsByConfigs :many
SELECT id, backup_config_id, COALESCE(database_id, '') AS database_id,
       COALESCE(s3_destination_id, '') AS s3_destination_id,
       COALESCE(sftp_destination_id, '') AS sftp_destination_id,
       COALESCE(parent_record_id, '') AS parent_record_id, status,
       COALESCE(file_path, '') AS file_path, file_size_bytes,
       COALESCE(s3_url, '') AS s3_url, COALESCE(sftp_url, '') AS sftp_url,
       COALESCE(logs, '') AS logs, started_at,
       COALESCE(completed_at::text, '') AS completed_at,
       protected_until, sha256, verified_at
FROM backup_records
WHERE backup_config_id = ANY($1::text[])
ORDER BY started_at DESC
LIMIT $2;
