-- +goose Up

CREATE TABLE IF NOT EXISTS app_services (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    environment_id TEXT NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    kind TEXT NOT NULL DEFAULT 'compose',
    name TEXT NOT NULL,
    icon TEXT NOT NULL DEFAULT 'git',
    image TEXT NOT NULL DEFAULT '',
    image_ref TEXT NOT NULL DEFAULT '',
    build TEXT NOT NULL DEFAULT '',
    dockerfile TEXT NOT NULL DEFAULT '',
    dockerfile_path TEXT NOT NULL DEFAULT '',
    repository_url TEXT NOT NULL DEFAULT '',
    git_user_id TEXT NOT NULL DEFAULT '',
    branch TEXT NOT NULL DEFAULT 'main',
    root_directory TEXT NOT NULL DEFAULT '/',
    runtime_mode TEXT NOT NULL DEFAULT 'web',
    install_command TEXT NOT NULL DEFAULT '',
    build_command TEXT NOT NULL DEFAULT '',
    start_command TEXT NOT NULL DEFAULT '',
    build_engine TEXT NOT NULL DEFAULT 'railpack',
    command TEXT NOT NULL DEFAULT '',
    static_output TEXT NOT NULL DEFAULT '',
    health_check_path TEXT NOT NULL DEFAULT '/',
    build_args_json TEXT NOT NULL DEFAULT '{}',
    ports_json TEXT NOT NULL DEFAULT '[]',
    depends_on_json TEXT NOT NULL DEFAULT '[]',
    environment_json TEXT NOT NULL DEFAULT '{}',
    volumes_json TEXT NOT NULL DEFAULT '[]',
    namespace_volumes BOOLEAN NOT NULL DEFAULT TRUE,
    command_argv_json TEXT NOT NULL DEFAULT '[]',
    restart TEXT NOT NULL DEFAULT 'unless-stopped',
    advanced_json TEXT NOT NULL DEFAULT '{}',
    exposed BOOLEAN NOT NULL DEFAULT FALSE,
    exposed_port TEXT NOT NULL DEFAULT '',
    internal_port INTEGER NOT NULL DEFAULT 3000,
    domain TEXT NOT NULL DEFAULT '',
    custom_domain TEXT NOT NULL DEFAULT '',
    domain_type TEXT NOT NULL DEFAULT 'free',
    public_endpoints_json TEXT NOT NULL DEFAULT '[]',
    replicas INTEGER NOT NULL DEFAULT 1,
    cpu_request DOUBLE PRECISION NOT NULL DEFAULT 0.5,
    memory_limit_mb INTEGER NOT NULL DEFAULT 512,
    cpu_limit DOUBLE PRECISION NOT NULL DEFAULT 0,
    memory_limit INTEGER NOT NULL DEFAULT 0,
    swap_disabled BOOLEAN NOT NULL DEFAULT FALSE,
    deploy_token TEXT NOT NULL DEFAULT '',
    enable_pr_previews BOOLEAN NOT NULL DEFAULT FALSE,
    maintenance_mode BOOLEAN NOT NULL DEFAULT FALSE,
    optimize BOOLEAN NOT NULL DEFAULT FALSE,
    stack TEXT NOT NULL DEFAULT '',
    stop_grace_period_seconds INTEGER NOT NULL DEFAULT 0,
    runtime_version TEXT NOT NULL DEFAULT '',
    spa_fallback BOOLEAN DEFAULT TRUE,
    build_image TEXT NOT NULL DEFAULT '',
    runtime_image TEXT NOT NULL DEFAULT '',
    registry_id TEXT REFERENCES registries(id) ON DELETE SET NULL,
    status TEXT NOT NULL DEFAULT 'stopped',
    container_id TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(project_id, name)
);

CREATE INDEX IF NOT EXISTS idx_services_project ON app_services(project_id);

CREATE INDEX IF NOT EXISTS idx_services_env ON app_services(environment_id);

CREATE OR REPLACE VIEW services AS SELECT * FROM app_services;

-- Unified encrypted environment variables (project-level when service_id IS NULL).
CREATE TABLE IF NOT EXISTS env_vars (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    service_id TEXT REFERENCES app_services(id) ON DELETE CASCADE,
    environment_id TEXT NOT NULL DEFAULT '',
    key TEXT NOT NULL,
    encrypted_value TEXT NOT NULL,
    is_secret BOOLEAN NOT NULL DEFAULT TRUE,
    target TEXT NOT NULL DEFAULT 'production',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_env_vars_project_env_key
    ON env_vars (project_id, environment_id, key) WHERE service_id IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_env_vars_service_env_key
    ON env_vars (project_id, environment_id, service_id, key) WHERE service_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_env_vars_project ON env_vars(project_id);

CREATE INDEX IF NOT EXISTS idx_env_vars_service ON env_vars(service_id);

CREATE INDEX IF NOT EXISTS idx_env_vars_environment ON env_vars(environment_id);

CREATE TABLE IF NOT EXISTS service_volumes (
    id TEXT PRIMARY KEY,
    service_id TEXT NOT NULL REFERENCES app_services(id) ON DELETE CASCADE,
    host_path TEXT NOT NULL,
    container_path TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_service_volumes_service ON service_volumes(service_id);

CREATE TABLE IF NOT EXISTS service_webhooks (
    id TEXT PRIMARY KEY,
    service_id TEXT NOT NULL REFERENCES app_services(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    secret TEXT NOT NULL DEFAULT '',
    events TEXT NOT NULL DEFAULT '',
    event_types TEXT NOT NULL DEFAULT '',
    include_pr_environments BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_service_webhooks_service ON service_webhooks(service_id);

CREATE TABLE IF NOT EXISTS log_drains (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL DEFAULT '',
    service_id TEXT NOT NULL REFERENCES app_services(id) ON DELETE CASCADE,
    drain_type TEXT NOT NULL,
    endpoint_url TEXT NOT NULL,
    auth_token TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS autoscaling_policies (
    service_id TEXT PRIMARY KEY REFERENCES app_services(id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    min_replicas INTEGER NOT NULL DEFAULT 1 CHECK(min_replicas BETWEEN 1 AND 10),
    max_replicas INTEGER NOT NULL DEFAULT 5 CHECK(max_replicas BETWEEN min_replicas AND 10),
    scale_up_cpu DOUBLE PRECISION NOT NULL DEFAULT 80 CHECK(scale_up_cpu > 0 AND scale_up_cpu <= 100),
    scale_down_cpu DOUBLE PRECISION NOT NULL DEFAULT 20 CHECK(scale_down_cpu >= 0 AND scale_down_cpu < scale_up_cpu),
    cooldown_seconds INTEGER NOT NULL DEFAULT 300 CHECK(cooldown_seconds BETWEEN 120 AND 86400),
    last_cpu DOUBLE PRECISION NOT NULL DEFAULT 0,
    last_decision TEXT NOT NULL DEFAULT '',
    last_evaluated_at TEXT NOT NULL DEFAULT '',
    last_scaled_at TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS serverless_functions_code (
    id TEXT PRIMARY KEY,
    service_id TEXT NOT NULL REFERENCES app_services(id) ON DELETE CASCADE,
    runtime TEXT NOT NULL,
    code_content TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(service_id)
);

CREATE TABLE IF NOT EXISTS pr_previews (
    id TEXT PRIMARY KEY,
    service_id TEXT REFERENCES app_services(id) ON DELETE CASCADE,
    project_id TEXT REFERENCES projects(id) ON DELETE CASCADE,
    pr_number INTEGER,
    branch TEXT,
    commit_hash TEXT,
    status TEXT,
    preview_domain TEXT,
    container_id TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE IF EXISTS service_webhooks;
DROP TABLE IF EXISTS service_volumes;
DROP TABLE IF EXISTS log_drains;
DROP TABLE IF EXISTS pr_previews;
DROP TABLE IF EXISTS serverless_functions_code;
DROP TABLE IF EXISTS autoscaling_policies;
DROP TABLE IF EXISTS env_vars;
DROP VIEW IF EXISTS services;
DROP TABLE IF EXISTS app_services;
