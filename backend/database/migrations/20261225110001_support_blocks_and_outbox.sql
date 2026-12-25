-- +goose Up

CREATE TABLE IF NOT EXISTS support_blocks (
    key TEXT PRIMARY KEY,
    kind TEXT NOT NULL CHECK (kind IN ('email', 'ip')),
    value TEXT NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE support_messages
    ADD COLUMN IF NOT EXISTS kind TEXT NOT NULL DEFAULT 'reply'
        CHECK (kind IN ('receipt', 'notification', 'reply', 'customer_reply')),
    ADD COLUMN IF NOT EXISTS resolve BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS attempts INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS next_attempt_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    ADD COLUMN IF NOT EXISTS lease_id TEXT,
    ADD COLUMN IF NOT EXISTS delivered_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS last_error TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_support_messages_pending
    ON support_messages (next_attempt_at)
    WHERE delivered_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_support_messages_pending;
ALTER TABLE support_messages
    DROP COLUMN IF EXISTS last_error,
    DROP COLUMN IF EXISTS delivered_at,
    DROP COLUMN IF EXISTS lease_id,
    DROP COLUMN IF EXISTS next_attempt_at,
    DROP COLUMN IF EXISTS attempts,
    DROP COLUMN IF EXISTS resolve,
    DROP COLUMN IF EXISTS kind;
DROP TABLE IF EXISTS support_blocks;
