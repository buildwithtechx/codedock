-- +goose Up

CREATE TABLE IF NOT EXISTS managed_workloads (
    id TEXT PRIMARY KEY,
    server_id TEXT NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
    organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    unit_name TEXT NOT NULL,
    kind TEXT NOT NULL DEFAULT 'manual' CHECK (kind IN ('manual', 'project', 'system')),
    encrypted_command TEXT NOT NULL DEFAULT '',
    working_dir TEXT NOT NULL DEFAULT '/root',
    encrypted_env TEXT NOT NULL DEFAULT '',
    restart_policy TEXT NOT NULL DEFAULT 'on-failure' CHECK (restart_policy IN ('no', 'on-failure', 'always')),
    status TEXT NOT NULL DEFAULT 'stopped' CHECK (status IN ('stopped', 'running', 'failed', 'deleted')),
    idempotency_key TEXT NOT NULL DEFAULT '',
    last_error TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_managed_workloads_unit ON managed_workloads(server_id, unit_name);
CREATE UNIQUE INDEX IF NOT EXISTS uq_managed_workloads_idempotency
    ON managed_workloads(server_id, idempotency_key) WHERE idempotency_key <> '';
CREATE INDEX IF NOT EXISTS idx_managed_workloads_server ON managed_workloads(server_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS managed_workloads;
