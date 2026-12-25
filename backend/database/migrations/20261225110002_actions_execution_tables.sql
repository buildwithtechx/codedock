-- +goose Up

CREATE TABLE IF NOT EXISTS action_jobs (
    id TEXT PRIMARY KEY,
    run_id TEXT NOT NULL REFERENCES action_runs(id) ON DELETE CASCADE,
    runner_id TEXT REFERENCES action_runners(id) ON DELETE SET NULL,
    name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'queued',
    spec_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    result_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    logs TEXT NOT NULL DEFAULT '',
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    duration_seconds INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_action_jobs_run ON action_jobs(run_id, created_at ASC);
CREATE INDEX IF NOT EXISTS idx_action_jobs_runner ON action_jobs(runner_id, status);

CREATE TABLE IF NOT EXISTS action_runner_sessions (
    id TEXT PRIMARY KEY,
    runner_id TEXT NOT NULL REFERENCES action_runners(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',
    capabilities_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_heartbeat_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (id, runner_id)
);
CREATE INDEX IF NOT EXISTS idx_action_runner_sessions_runner ON action_runner_sessions(runner_id, status);
CREATE INDEX IF NOT EXISTS idx_action_runner_sessions_heartbeat ON action_runner_sessions(last_heartbeat_at DESC);

CREATE TABLE IF NOT EXISTS action_events (
    id TEXT PRIMARY KEY,
    run_id TEXT NOT NULL REFERENCES action_runs(id) ON DELETE CASCADE,
    job_id TEXT REFERENCES action_jobs(id) ON DELETE CASCADE,
    runner_id TEXT REFERENCES action_runners(id) ON DELETE SET NULL,
    kind TEXT NOT NULL,
    message TEXT NOT NULL DEFAULT '',
    payload_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_action_events_run ON action_events(run_id, created_at ASC);
CREATE INDEX IF NOT EXISTS idx_action_events_job ON action_events(job_id, created_at ASC);

CREATE TABLE IF NOT EXISTS action_commands (
    id TEXT PRIMARY KEY,
    runner_id TEXT NOT NULL REFERENCES action_runners(id) ON DELETE CASCADE,
    session_id TEXT,
    run_id TEXT REFERENCES action_runs(id) ON DELETE CASCADE,
    job_id TEXT REFERENCES action_jobs(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    payload_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL DEFAULT 'pending',
    result_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    leased_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (session_id, runner_id) REFERENCES action_runner_sessions(id, runner_id) ON DELETE SET NULL (session_id)
);
CREATE INDEX IF NOT EXISTS idx_action_commands_runner_status ON action_commands(runner_id, status, created_at ASC);

-- +goose Down
DROP TABLE IF EXISTS action_commands;
DROP TABLE IF EXISTS action_events;
DROP TABLE IF EXISTS action_runner_sessions;
DROP TABLE IF EXISTS action_jobs;
