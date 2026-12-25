-- +goose Up

CREATE TABLE IF NOT EXISTS deployments (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    service_id TEXT REFERENCES app_services(id) ON DELETE SET NULL,
    branch TEXT NOT NULL DEFAULT 'main',
    commit_hash TEXT NOT NULL DEFAULT '',
    commit_message TEXT NOT NULL DEFAULT '',
    commit_sha_before TEXT NOT NULL DEFAULT '',
    "trigger" TEXT NOT NULL DEFAULT 'manual',
    environment TEXT NOT NULL DEFAULT 'production',
    framework TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'queued',
    image_ref TEXT NOT NULL DEFAULT '',
    build_duration_ms INTEGER NOT NULL DEFAULT 0,
    version INTEGER NOT NULL DEFAULT 1,
    build_logs TEXT NOT NULL DEFAULT '',
    container_id TEXT NOT NULL DEFAULT '',
    resource_issue TEXT,
    restart_loop TEXT,
    artifact_retained_at TIMESTAMPTZ,
    pinned BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    finished_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_deployments_project ON deployments(project_id);

CREATE INDEX IF NOT EXISTS idx_deployments_service ON deployments(service_id);

CREATE INDEX IF NOT EXISTS idx_deployments_retention ON deployments (project_id, created_at DESC)
    WHERE status IN ('READY', 'ACTIVE', 'SUCCESS', 'PARTIAL_FAILURE') OR artifact_retained_at IS NOT NULL OR pinned = TRUE;

CREATE TABLE IF NOT EXISTS service_deployments (
    id TEXT PRIMARY KEY,
    deployment_id TEXT NOT NULL REFERENCES deployments(id) ON DELETE CASCADE,
    service_id TEXT NOT NULL REFERENCES app_services(id) ON DELETE CASCADE,
    image_ref TEXT NOT NULL DEFAULT '',
    container_id TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'queued',
    error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(deployment_id, service_id)
);

CREATE INDEX IF NOT EXISTS idx_service_deployments_dep ON service_deployments(deployment_id);

CREATE TABLE IF NOT EXISTS compose_stacks (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    environment_id TEXT NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    encrypted_config TEXT NOT NULL,
    revision INTEGER NOT NULL DEFAULT 1,
    status TEXT NOT NULL DEFAULT 'saved',
    error TEXT NOT NULL DEFAULT '',
    results TEXT NOT NULL DEFAULT '[]',
    updated_at TEXT NOT NULL,
    UNIQUE(project_id, name)
);

CREATE TABLE IF NOT EXISTS topology_dependencies (
    environment_id TEXT NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
    source TEXT NOT NULL,
    target TEXT NOT NULL,
    PRIMARY KEY(environment_id, source, target),
    CHECK(source <> target)
);

CREATE TABLE IF NOT EXISTS operations (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    project_id TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL,
    target TEXT NOT NULL,
    status TEXT NOT NULL,
    phase TEXT NOT NULL DEFAULT '',
    effects TEXT NOT NULL,
    encrypted_payload TEXT NOT NULL,
    snapshot TEXT NOT NULL,
    token_hash TEXT NOT NULL,
    error TEXT NOT NULL DEFAULT '',
    logs TEXT NOT NULL DEFAULT '',
    expires_at INTEGER NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS operations_active_target ON operations(target) WHERE status IN ('RUNNING','CANCELLING');

CREATE TABLE IF NOT EXISTS service_runtimes (
    service_id TEXT PRIMARY KEY REFERENCES app_services(id) ON DELETE CASCADE,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    encrypted_config TEXT NOT NULL,
    encrypted_journal TEXT NOT NULL DEFAULT '',
    runtime_kind TEXT NOT NULL DEFAULT 'docker',
    revision INTEGER NOT NULL DEFAULT 1,
    status TEXT NOT NULL DEFAULT 'CONFIGURED',
    error TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS runtime_desired (
    service_id TEXT PRIMARY KEY REFERENCES service_runtimes(service_id) ON DELETE CASCADE,
    encrypted_workload TEXT NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS runtime_desired;
DROP TABLE IF EXISTS service_runtimes;
DROP TABLE IF EXISTS operations;
DROP TABLE IF EXISTS topology_dependencies;
DROP TABLE IF EXISTS compose_stacks;
DROP TABLE IF EXISTS service_deployments;
DROP TABLE IF EXISTS deployments;
