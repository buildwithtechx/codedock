-- +goose Up

CREATE TABLE IF NOT EXISTS s3_destinations (
    id TEXT PRIMARY KEY,
    organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    provider TEXT NOT NULL DEFAULT 's3',
    endpoint TEXT NOT NULL,
    bucket TEXT NOT NULL,
    region TEXT NOT NULL,
    path_prefix TEXT NOT NULL DEFAULT '',
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    last_verified_at TIMESTAMPTZ,
    last_verify_error TEXT NOT NULL DEFAULT '',
    access_key_id TEXT NOT NULL,
    secret_access_key TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sftp_destinations (
    id TEXT PRIMARY KEY,
    organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE,
    project_id TEXT REFERENCES projects(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    host TEXT NOT NULL,
    port INTEGER NOT NULL DEFAULT 22,
    username TEXT NOT NULL,
    password TEXT NOT NULL DEFAULT '',
    private_key TEXT NOT NULL DEFAULT '',
    path_prefix TEXT NOT NULL DEFAULT '',
    last_verified_at TIMESTAMPTZ,
    last_verify_error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS redis_snapshots (
    id TEXT PRIMARY KEY,
    database_id TEXT NOT NULL REFERENCES cluster_databases(id) ON DELETE CASCADE,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    cluster_id TEXT NOT NULL REFERENCES clusters(id) ON DELETE CASCADE,
    s3_destination_id TEXT REFERENCES s3_destinations(id) ON DELETE SET NULL,
    s3_key TEXT NOT NULL,
    size_bytes INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'COMPLETED',
    error TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_redis_snapshots_database ON redis_snapshots(database_id);

CREATE TABLE IF NOT EXISTS backup_policy_batches (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    schedule TEXT NOT NULL,
    timezone TEXT NOT NULL DEFAULT 'UTC',
    timeout INTEGER NOT NULL DEFAULT 3600,
    status TEXT NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS backup_configs (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL DEFAULT '',
    project_id TEXT NOT NULL DEFAULT '',
    database_id TEXT REFERENCES databases(id) ON DELETE SET NULL,
    service_id TEXT REFERENCES app_services(id) ON DELETE SET NULL,
    volume_name TEXT NOT NULL DEFAULT '',
    s3_destination_id TEXT REFERENCES s3_destinations(id) ON DELETE SET NULL,
    sftp_destination_id TEXT,
    parent_batch_id TEXT,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    db_user TEXT NOT NULL DEFAULT '',
    db_password TEXT NOT NULL DEFAULT '',
    backup_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    s3_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    sftp_enabled BOOLEAN DEFAULT FALSE,
    disable_local BOOLEAN NOT NULL DEFAULT FALSE,
    pre_deployment BOOLEAN NOT NULL DEFAULT FALSE,
    incremental BOOLEAN DEFAULT FALSE,
    quiesce_command TEXT DEFAULT '',
    unquiesce_command TEXT DEFAULT '',
    custom_backup_command TEXT DEFAULT '',
    custom_restore_command TEXT DEFAULT '',
    file_source_path TEXT DEFAULT '',
    schedule TEXT NOT NULL,
    timezone TEXT NOT NULL DEFAULT 'UTC',
    timeout INTEGER NOT NULL DEFAULT 3600,
    retention_days INTEGER NOT NULL DEFAULT 7,
    max_backups INTEGER NOT NULL DEFAULT 0,
    max_storage_gb INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS backup_records (
    id TEXT PRIMARY KEY,
    backup_config_id TEXT NOT NULL REFERENCES backup_configs(id) ON DELETE CASCADE,
    database_id TEXT,
    s3_destination_id TEXT,
    sftp_destination_id TEXT,
    parent_record_id TEXT,
    status TEXT NOT NULL DEFAULT 'running',
    file_path TEXT NOT NULL DEFAULT '',
    file_size_bytes INTEGER NOT NULL DEFAULT 0,
    s3_url TEXT NOT NULL DEFAULT '',
    sftp_url TEXT DEFAULT '',
    protected_until INTEGER NOT NULL DEFAULT 0,
    sha256 TEXT NOT NULL DEFAULT '',
    verified_at TEXT NOT NULL DEFAULT '',
    logs TEXT NOT NULL DEFAULT '',
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_backup_records_config ON backup_records(backup_config_id);

-- +goose Down
DROP TABLE IF EXISTS backup_records;
DROP TABLE IF EXISTS backup_configs;
DROP TABLE IF EXISTS backup_policy_batches;
DROP TABLE IF EXISTS redis_snapshots;
DROP TABLE IF EXISTS sftp_destinations;
DROP TABLE IF EXISTS s3_destinations;
