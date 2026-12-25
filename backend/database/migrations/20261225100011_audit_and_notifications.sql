-- +goose Up

CREATE TABLE IF NOT EXISTS audit_logs (
    id TEXT PRIMARY KEY,
    organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL,
    action TEXT NOT NULL,
    resource TEXT NOT NULL,
    details TEXT NOT NULL DEFAULT '',
    ip_address TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_user_created ON audit_logs(user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS audit_settings (
    organization_id TEXT PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    retention_days INTEGER NOT NULL DEFAULT 90,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS notification_settings (
    id TEXT PRIMARY KEY,
    organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE,
    discord_webhook_url TEXT NOT NULL DEFAULT '',
    discord_ping_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    discord_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    slack_webhook_url TEXT NOT NULL DEFAULT '',
    slack_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    telegram_bot_token TEXT NOT NULL DEFAULT '',
    telegram_chat_id TEXT NOT NULL DEFAULT '',
    telegram_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    smtp_host TEXT NOT NULL DEFAULT '',
    smtp_port INTEGER NOT NULL DEFAULT 587,
    smtp_user TEXT NOT NULL DEFAULT '',
    smtp_password TEXT NOT NULL DEFAULT '',
    smtp_from_name TEXT NOT NULL DEFAULT '',
    smtp_from_address TEXT NOT NULL DEFAULT '',
    smtp_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    resend_api_key TEXT NOT NULL DEFAULT '',
    resend_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    pushover_user_key TEXT NOT NULL DEFAULT '',
    pushover_api_token TEXT NOT NULL DEFAULT '',
    pushover_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    generic_webhook_url TEXT NOT NULL DEFAULT '',
    generic_webhook_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    expo_push_token TEXT NOT NULL DEFAULT '',
    expo_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    notification_alerts BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS notification_subscriptions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    category TEXT NOT NULL,
    channels JSONB NOT NULL DEFAULT '[]',
    enabled BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, organization_id, category)
);

CREATE INDEX IF NOT EXISTS idx_notification_subscriptions_org ON notification_subscriptions(organization_id);

CREATE TABLE IF NOT EXISTS notification_defaults (
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    category TEXT NOT NULL,
    channels JSONB NOT NULL DEFAULT '[]',
    enabled BOOLEAN NOT NULL DEFAULT true,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY(organization_id, category)
);

CREATE TABLE IF NOT EXISTS notification_deliveries (
    id TEXT PRIMARY KEY,
    event_type TEXT NOT NULL DEFAULT '',
    channel TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    success BOOLEAN NOT NULL DEFAULT FALSE,
    error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_notification_deliveries_created ON notification_deliveries(created_at DESC);

CREATE TABLE IF NOT EXISTS notification_device_tokens (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token TEXT NOT NULL UNIQUE,
    platform TEXT NOT NULL DEFAULT 'expo',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_notification_device_tokens_user ON notification_device_tokens(user_id);

-- +goose Down
DROP TABLE IF EXISTS notification_device_tokens;
DROP TABLE IF EXISTS notification_deliveries;
DROP TABLE IF EXISTS notification_defaults;
DROP TABLE IF EXISTS notification_subscriptions;
DROP TABLE IF EXISTS notification_settings;
DROP TABLE IF EXISTS audit_settings;
DROP TABLE IF EXISTS audit_logs;
