-- +goose Up

CREATE TABLE IF NOT EXISTS user_git_providers (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    encrypted_access_token TEXT NOT NULL,
    account_name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, provider)
);

CREATE TABLE IF NOT EXISTS github_apps (
    id TEXT PRIMARY KEY,
    organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    app_id TEXT NOT NULL,
    installation_id TEXT NOT NULL DEFAULT '',
    client_id TEXT NOT NULL,
    client_secret TEXT NOT NULL,
    webhook_secret TEXT NOT NULL,
    private_key TEXT NOT NULL,
    is_public BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS webhook_deliveries (
    id TEXT PRIMARY KEY,
    organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE,
    project_id TEXT REFERENCES projects(id) ON DELETE CASCADE,
    source TEXT NOT NULL,
    hook_id TEXT,
    delivery_id TEXT,
    event TEXT NOT NULL,
    auth_result TEXT,
    outcome TEXT NOT NULL,
    action_ref TEXT,
    status_code INTEGER,
    error TEXT,
    summary JSONB,
    client_ip TEXT,
    user_agent TEXT,
    duration_ms INTEGER,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_webhook_deliveries_github_delivery
    ON webhook_deliveries (source, delivery_id) WHERE source = 'github' AND delivery_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_project ON webhook_deliveries (project_id, received_at DESC);

CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_org ON webhook_deliveries (organization_id, received_at DESC);

CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_hook ON webhook_deliveries (hook_id, received_at DESC);

CREATE TABLE IF NOT EXISTS server_settings (
    id TEXT PRIMARY KEY,
    traefik_wildcard_ip TEXT NOT NULL DEFAULT '127.0.0.1',
    registration_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    registration_domain_allowlist TEXT NOT NULL DEFAULT '',
    custom_dns_resolvers TEXT NOT NULL DEFAULT '',
    dns_validation_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    ip_allowlist TEXT NOT NULL DEFAULT '',
    mcp_server_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    telemetry_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    default_wildcard_domain TEXT NOT NULL DEFAULT '',
    update_check_cron TEXT NOT NULL DEFAULT '0 * * * *',
    auto_update_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    current_version TEXT NOT NULL DEFAULT '0.1.0',
    latest_version TEXT NOT NULL DEFAULT '0.1.0',
    last_update_check TEXT NOT NULL DEFAULT '',
    updated_at TEXT,
    site_name TEXT NOT NULL DEFAULT '',
    public_ipv4 TEXT NOT NULL DEFAULT '',
    public_ipv6 TEXT NOT NULL DEFAULT '',
    show_sponsorship_popup BOOLEAN NOT NULL DEFAULT TRUE,
    disable_two_step_confirmation BOOLEAN NOT NULL DEFAULT FALSE,
    panel_domain TEXT NOT NULL DEFAULT '',
    concurrent_builds INTEGER NOT NULL DEFAULT 2,
    deployment_timeout INTEGER NOT NULL DEFAULT 3600,
    server_timezone TEXT NOT NULL DEFAULT 'UTC',
    docker_cleanup_cron TEXT NOT NULL DEFAULT '0 0 * * *',
    disk_usage_threshold INTEGER NOT NULL DEFAULT 80,
    disk_usage_cron TEXT NOT NULL DEFAULT '0 23 * * *',
    cloudflare_api_token TEXT NOT NULL DEFAULT '',
    namecheap_api_user TEXT NOT NULL DEFAULT '',
    namecheap_api_key TEXT NOT NULL DEFAULT '',
    namecheap_client_ip TEXT NOT NULL DEFAULT '',
    spaceship_api_key TEXT NOT NULL DEFAULT '',
    spaceship_api_secret TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS self_hosted_config (
    id TEXT PRIMARY KEY,
    jwt_secret TEXT NOT NULL DEFAULT '',
    refresh_secret TEXT NOT NULL DEFAULT '',
    telemetry_salt TEXT NOT NULL DEFAULT '',
    tls_email TEXT NOT NULL DEFAULT '',
    wildcard_domain TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS ai_settings (
    id TEXT PRIMARY KEY,
    organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE,
    default_provider TEXT NOT NULL DEFAULT 'none',
    openai_key TEXT NOT NULL DEFAULT '',
    openai_model TEXT NOT NULL DEFAULT '',
    anthropic_key TEXT NOT NULL DEFAULT '',
    anthropic_model TEXT NOT NULL DEFAULT '',
    google_key TEXT NOT NULL DEFAULT '',
    google_model TEXT NOT NULL DEFAULT '',
    mistral_key TEXT NOT NULL DEFAULT '',
    mistral_model TEXT NOT NULL DEFAULT '',
    groq_key TEXT NOT NULL DEFAULT '',
    groq_model TEXT NOT NULL DEFAULT '',
    deepseek_key TEXT NOT NULL DEFAULT '',
    deepseek_model TEXT NOT NULL DEFAULT '',
    xai_key TEXT NOT NULL DEFAULT '',
    xai_model TEXT NOT NULL DEFAULT '',
    moonshot_key TEXT NOT NULL DEFAULT '',
    moonshot_model TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS mail_servers (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    server_id TEXT REFERENCES servers(id) ON DELETE CASCADE,
    domain TEXT NOT NULL UNIQUE,
    hostname TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'installing',
    dkim_selector TEXT NOT NULL DEFAULT 'mail',
    dkim_private_key TEXT NOT NULL DEFAULT '',
    dkim_public_key TEXT NOT NULL DEFAULT '',
    spf_record TEXT NOT NULL DEFAULT '',
    dmarc_record TEXT NOT NULL DEFAULT '',
    smtp_port INTEGER NOT NULL DEFAULT 587,
    imap_port INTEGER NOT NULL DEFAULT 993,
    maild_url TEXT NOT NULL DEFAULT '',
    webmail_url TEXT NOT NULL DEFAULT '',
    api_token TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_mail_server_org_domain UNIQUE (organization_id, domain)
);

CREATE INDEX IF NOT EXISTS idx_mail_server_org ON mail_servers(organization_id);

CREATE INDEX IF NOT EXISTS idx_mail_servers_server ON mail_servers(server_id);

CREATE TABLE IF NOT EXISTS mail_inbound_rules (
    id TEXT PRIMARY KEY,
    mail_server_id TEXT NOT NULL REFERENCES mail_servers(id) ON DELETE CASCADE,
    recipient_pattern TEXT NOT NULL,
    action TEXT NOT NULL DEFAULT 'webhook',
    forward_target TEXT NOT NULL DEFAULT '',
    webhook_url TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS migration_sources (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL DEFAULT '',
    ssh_host TEXT NOT NULL DEFAULT '',
    ssh_port INTEGER NOT NULL DEFAULT 22,
    ssh_user TEXT NOT NULL DEFAULT 'root',
    ssh_auth_method TEXT NOT NULL DEFAULT 'key',
    ssh_key TEXT NOT NULL DEFAULT '',
    ssh_password TEXT NOT NULL DEFAULT '',
    fingerprint TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS migration_runs (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL DEFAULT '',
    source_id TEXT NOT NULL DEFAULT '',
    source_kind TEXT NOT NULL DEFAULT 'external',
    project_id TEXT NOT NULL DEFAULT '',
    target_server_id TEXT NOT NULL DEFAULT '',
    mode TEXT NOT NULL DEFAULT 'move',
    status TEXT NOT NULL DEFAULT 'pending',
    phase TEXT NOT NULL DEFAULT '',
    selection TEXT NOT NULL DEFAULT '',
    progress TEXT NOT NULL DEFAULT '',
    logs TEXT NOT NULL DEFAULT '',
    prompt TEXT NOT NULL DEFAULT '',
    token_hash TEXT NOT NULL DEFAULT '',
    error TEXT NOT NULL DEFAULT '',
    cancel_requested INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_migration_runs_org ON migration_runs(organization_id);

CREATE INDEX IF NOT EXISTS idx_migration_runs_source ON migration_runs(source_id);

CREATE TABLE IF NOT EXISTS takeover_runs (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    source_host TEXT NOT NULL,
    source_platform TEXT NOT NULL DEFAULT 'docker',
    status TEXT NOT NULL DEFAULT 'scanning',
    discovered_json TEXT NOT NULL DEFAULT '',
    adopted_project_ids TEXT NOT NULL DEFAULT '',
    error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS custom_app_templates (
    id TEXT PRIMARY KEY,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    app_id TEXT NOT NULL,
    template JSONB NOT NULL,
    created_by_user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_custom_app_template_org_app UNIQUE (organization_id, app_id)
);

CREATE INDEX IF NOT EXISTS idx_custom_app_template_org ON custom_app_templates(organization_id);

-- +goose Down
DROP TABLE IF EXISTS custom_app_templates;
DROP TABLE IF EXISTS takeover_runs;
DROP TABLE IF EXISTS migration_runs;
DROP TABLE IF EXISTS migration_sources;
DROP TABLE IF EXISTS mail_inbound_rules;
DROP TABLE IF EXISTS mail_servers;
DROP TABLE IF EXISTS ai_settings;
DROP TABLE IF EXISTS self_hosted_config;
DROP TABLE IF EXISTS server_settings;
DROP TABLE IF EXISTS webhook_deliveries;
DROP TABLE IF EXISTS github_apps;
DROP TABLE IF EXISTS user_git_providers;
