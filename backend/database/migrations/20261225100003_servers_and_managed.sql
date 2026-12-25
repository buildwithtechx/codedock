-- +goose Up

CREATE TABLE IF NOT EXISTS servers (
    id TEXT PRIMARY KEY,
    organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL,
    name TEXT NOT NULL,
    ip_address TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'online',
    is_local BOOLEAN NOT NULL DEFAULT FALSE,
    ssh_host TEXT NOT NULL DEFAULT '',
    ssh_port INTEGER NOT NULL DEFAULT 22,
    ssh_user TEXT NOT NULL DEFAULT 'root',
    ssh_auth_method TEXT NOT NULL DEFAULT 'key',
    ssh_key TEXT NOT NULL DEFAULT '',
    ssh_private_key TEXT NOT NULL DEFAULT '',
    ssh_password TEXT NOT NULL DEFAULT '',
    ssh_transport TEXT NOT NULL DEFAULT 'direct',
    ssh_jump_host TEXT NOT NULL DEFAULT '',
    worker_token TEXT NOT NULL DEFAULT '',
    provider TEXT NOT NULL DEFAULT '',
    external_id TEXT NOT NULL DEFAULT '',
    region TEXT NOT NULL DEFAULT '',
    server_type TEXT NOT NULL DEFAULT '',
    build_cache_budget_bytes BIGINT CHECK (build_cache_budget_bytes IS NULL OR build_cache_budget_bytes BETWEEN 1073741824 AND 70368744177664),
    last_seen_at TIMESTAMPTZ,
    metrics TEXT NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_servers_user ON servers(user_id);

CREATE INDEX IF NOT EXISTS idx_servers_org ON servers(organization_id);

CREATE TABLE IF NOT EXISTS managed_providers (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    provider TEXT NOT NULL DEFAULT 'hetzner',
    label TEXT NOT NULL DEFAULT '',
    encrypted_token TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(id, organization_id)
);

CREATE TABLE IF NOT EXISTS managed_quotas (
    organization_id TEXT PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    max_servers INTEGER NOT NULL DEFAULT 5,
    max_memory_gb INTEGER NOT NULL DEFAULT 32,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS managed_servers (
    server_id TEXT PRIMARY KEY REFERENCES servers(id) ON DELETE CASCADE,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    credential_id TEXT NOT NULL,
    ssh_key_name TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (credential_id, organization_id) REFERENCES managed_providers(id, organization_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_managed_servers_org ON managed_servers(organization_id);

-- +goose Down
DROP TABLE IF EXISTS managed_servers;
DROP TABLE IF EXISTS managed_quotas;
DROP TABLE IF EXISTS managed_providers;
DROP TABLE IF EXISTS servers;
