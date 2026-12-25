-- +goose Up

CREATE TABLE IF NOT EXISTS databases (
    id TEXT PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    engine TEXT NOT NULL,
    version TEXT NOT NULL,
    port INTEGER NOT NULL,
    external_port INTEGER NOT NULL DEFAULT 0,
    internal_host TEXT NOT NULL DEFAULT '',
    username TEXT NOT NULL,
    encrypted_password TEXT NOT NULL,
    database_name TEXT NOT NULL,
    volume_path TEXT NOT NULL DEFAULT '',
    container_id TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'stopped',
    internal_dns TEXT NOT NULL DEFAULT '',
    external_dns TEXT NOT NULL DEFAULT '',
    custom_args TEXT NOT NULL DEFAULT '',
    environment_id TEXT NOT NULL DEFAULT '',
    project_id TEXT NOT NULL DEFAULT '',
    cpu_limit DOUBLE PRECISION NOT NULL DEFAULT 0,
    memory_limit INTEGER NOT NULL DEFAULT 0,
    logical_replication BOOLEAN NOT NULL DEFAULT FALSE,
    server_id TEXT REFERENCES servers(id) ON DELETE SET NULL,
    organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_databases_project ON databases(project_id);

CREATE TABLE IF NOT EXISTS clusters (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    version TEXT NOT NULL,
    controls INTEGER NOT NULL DEFAULT 1,
    nodes_json TEXT NOT NULL,
    encrypted_token TEXT NOT NULL,
    revision INTEGER NOT NULL DEFAULT 1,
    status TEXT NOT NULL DEFAULT 'saved',
    error TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS cluster_upgrade_journals (
    cluster_id TEXT PRIMARY KEY REFERENCES clusters(id) ON DELETE CASCADE,
    encrypted_plan TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS cluster_databases (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    cluster_id TEXT REFERENCES clusters(id) ON DELETE CASCADE,
    server_id TEXT REFERENCES servers(id) ON DELETE SET NULL,
    name TEXT NOT NULL,
    engine TEXT NOT NULL,
    version TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'provisioning',
    intent TEXT NOT NULL DEFAULT 'apply',
    port INTEGER NOT NULL,
    external_port INTEGER NOT NULL DEFAULT 0,
    internal_host TEXT NOT NULL DEFAULT '',
    username TEXT NOT NULL,
    database_name TEXT NOT NULL,
    secret_encrypted TEXT NOT NULL,
    encrypted_config TEXT NOT NULL DEFAULT '',
    error TEXT NOT NULL DEFAULT '',
    env_key TEXT NOT NULL DEFAULT '',
    container_id TEXT NOT NULL DEFAULT '',
    internal_dns TEXT NOT NULL DEFAULT '',
    external_dns TEXT NOT NULL DEFAULT '',
    progress_json TEXT NOT NULL DEFAULT '{"steps":[],"logs":[]}',
    backup_request_id TEXT NOT NULL DEFAULT '',
    cpu_limit DOUBLE PRECISION NOT NULL DEFAULT 0,
    memory_limit INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_cluster_db_project ON cluster_databases(project_id);

CREATE INDEX IF NOT EXISTS idx_cluster_databases_cluster ON cluster_databases(cluster_id);

-- +goose Down
DROP TABLE IF EXISTS cluster_databases;
DROP TABLE IF EXISTS cluster_upgrade_journals;
DROP TABLE IF EXISTS clusters;
DROP TABLE IF EXISTS databases;
