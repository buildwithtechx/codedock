-- name: GetGlobalNotificationSettings :one
SELECT id, discord_webhook_url, discord_ping_enabled, discord_enabled,
       slack_webhook_url, slack_enabled, telegram_bot_token, telegram_chat_id,
       telegram_enabled, smtp_host, smtp_port, smtp_user, smtp_password,
       smtp_from_name, smtp_from_address, smtp_enabled, resend_api_key,
       resend_enabled, pushover_user_key, pushover_api_token, pushover_enabled,
       generic_webhook_url, generic_webhook_enabled, expo_push_token,
       expo_enabled, notification_alerts, created_at, updated_at
FROM notification_settings
WHERE id = 'global'
LIMIT 1;

-- name: CreateNotificationSettings :exec
INSERT INTO notification_settings (
    id, discord_webhook_url, discord_ping_enabled, discord_enabled,
    slack_webhook_url, slack_enabled, telegram_bot_token, telegram_chat_id,
    telegram_enabled, smtp_host, smtp_port, smtp_user, smtp_password,
    smtp_from_name, smtp_from_address, smtp_enabled, resend_api_key,
    resend_enabled, pushover_user_key, pushover_api_token, pushover_enabled,
    generic_webhook_url, generic_webhook_enabled, expo_push_token,
    expo_enabled, notification_alerts, created_at, updated_at
) VALUES (
    $1, $2, $3, $4,
    $5, $6, $7, $8,
    $9, $10, $11, $12, $13,
    $14, $15, $16, $17,
    $18, $19, $20, $21,
    $22, $23, $24,
    $25, $26, $27, $28
);

-- name: UpsertNotificationSettings :exec
INSERT INTO notification_settings (
    id, discord_webhook_url, discord_ping_enabled, discord_enabled,
    slack_webhook_url, slack_enabled, telegram_bot_token, telegram_chat_id,
    telegram_enabled, smtp_host, smtp_port, smtp_user, smtp_password,
    smtp_from_name, smtp_from_address, smtp_enabled, resend_api_key,
    resend_enabled, pushover_user_key, pushover_api_token, pushover_enabled,
    generic_webhook_url, generic_webhook_enabled, expo_push_token,
    expo_enabled, notification_alerts, created_at, updated_at
) VALUES (
    $1, $2, $3, $4,
    $5, $6, $7, $8,
    $9, $10, $11, $12, $13,
    $14, $15, $16, $17,
    $18, $19, $20, $21,
    $22, $23, $24,
    $25, $26, $27, $28
)
ON CONFLICT (id) DO UPDATE SET
    discord_webhook_url = EXCLUDED.discord_webhook_url,
    discord_ping_enabled = EXCLUDED.discord_ping_enabled,
    discord_enabled = EXCLUDED.discord_enabled,
    slack_webhook_url = EXCLUDED.slack_webhook_url,
    slack_enabled = EXCLUDED.slack_enabled,
    telegram_bot_token = EXCLUDED.telegram_bot_token,
    telegram_chat_id = EXCLUDED.telegram_chat_id,
    telegram_enabled = EXCLUDED.telegram_enabled,
    smtp_host = EXCLUDED.smtp_host,
    smtp_port = EXCLUDED.smtp_port,
    smtp_user = EXCLUDED.smtp_user,
    smtp_password = EXCLUDED.smtp_password,
    smtp_from_name = EXCLUDED.smtp_from_name,
    smtp_from_address = EXCLUDED.smtp_from_address,
    smtp_enabled = EXCLUDED.smtp_enabled,
    resend_api_key = EXCLUDED.resend_api_key,
    resend_enabled = EXCLUDED.resend_enabled,
    pushover_user_key = EXCLUDED.pushover_user_key,
    pushover_api_token = EXCLUDED.pushover_api_token,
    pushover_enabled = EXCLUDED.pushover_enabled,
    generic_webhook_url = EXCLUDED.generic_webhook_url,
    generic_webhook_enabled = EXCLUDED.generic_webhook_enabled,
    expo_push_token = EXCLUDED.expo_push_token,
    expo_enabled = EXCLUDED.expo_enabled,
    notification_alerts = EXCLUDED.notification_alerts,
    updated_at = EXCLUDED.updated_at;

-- name: ListNotificationSubscriptions :many
SELECT id, user_id, organization_id, category, channels, enabled,
       to_char(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"') AS created_at,
       to_char(updated_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"') AS updated_at
FROM notification_subscriptions
WHERE user_id = $1
  AND ($2::text = '' OR organization_id = $2::text)
ORDER BY category ASC;

-- name: UpsertNotificationSubscription :exec
INSERT INTO notification_subscriptions (
    id, user_id, organization_id, category, channels, enabled, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
)
ON CONFLICT (user_id, organization_id, category) DO UPDATE SET
    channels = EXCLUDED.channels,
    enabled = EXCLUDED.enabled,
    updated_at = CURRENT_TIMESTAMP;

-- name: ListNotificationDefaults :many
SELECT organization_id, category, channels, enabled,
       to_char(updated_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"') AS updated_at
FROM notification_defaults
WHERE organization_id = $1
ORDER BY category ASC;

-- name: UpsertNotificationDefault :exec
INSERT INTO notification_defaults (
    organization_id, category, channels, enabled, updated_at
) VALUES (
    $1, $2, $3, $4, CURRENT_TIMESTAMP
)
ON CONFLICT (organization_id, category) DO UPDATE SET
    channels = EXCLUDED.channels,
    enabled = EXCLUDED.enabled,
    updated_at = CURRENT_TIMESTAMP;

-- name: RecordNotificationDelivery :exec
INSERT INTO notification_deliveries (id, event_type, channel, title, success, error)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: ListNotificationDeliveries :many
SELECT id, event_type, channel, title, success, COALESCE(error, '') AS error, created_at
FROM notification_deliveries
ORDER BY created_at DESC, id DESC
LIMIT $1;

-- name: UpsertNotificationDeviceToken :one
INSERT INTO notification_device_tokens (id, user_id, token, platform, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $5)
ON CONFLICT (token) DO UPDATE SET
    user_id = EXCLUDED.user_id,
    platform = EXCLUDED.platform,
    updated_at = EXCLUDED.updated_at
RETURNING id, user_id, token, platform, created_at, updated_at;

-- name: DeleteNotificationDeviceToken :exec
DELETE FROM notification_device_tokens
WHERE token = $1
  AND ($2::text = '' OR user_id = $2::text);

-- name: ListNotificationDeviceTokensByUser :many
SELECT id, user_id, token, platform, created_at, updated_at
FROM notification_device_tokens
WHERE user_id = $1
ORDER BY updated_at DESC;

-- name: ListAllNotificationDeviceTokens :many
SELECT id, user_id, token, platform, created_at, updated_at
FROM notification_device_tokens
ORDER BY updated_at DESC;

-- name: CreateChatAppConnection :exec
INSERT INTO chat_app_connections (
    id, user_id, provider, transport, purpose, name, bot_username,
    credentials_encrypted, config, enabled, status, last_error, last_event_at,
    created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12, $13,
    $14, $15
);

-- name: GetChatAppConnectionByID :one
SELECT id, user_id, provider, transport, purpose, name, bot_username,
       credentials_encrypted, config, enabled, status, last_error, last_event_at,
       created_at, updated_at
FROM chat_app_connections
WHERE id = $1;

-- name: ListChatAppConnectionsByUser :many
SELECT id, user_id, provider, transport, purpose, name, bot_username,
       credentials_encrypted, config, enabled, status, last_error, last_event_at,
       created_at, updated_at
FROM chat_app_connections
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: UpdateChatAppConnection :exec
UPDATE chat_app_connections
SET transport = $2,
    purpose = $3,
    name = $4,
    bot_username = $5,
    credentials_encrypted = $6,
    config = $7,
    enabled = $8,
    status = $9,
    last_error = $10,
    last_event_at = $11,
    updated_at = $12
WHERE id = $1;

-- name: DeleteChatAppConnection :exec
DELETE FROM chat_app_connections
WHERE id = $1;

-- name: UpsertChatAppIdentity :exec
INSERT INTO chat_app_identities (
    id, connection_id, user_id, provider, external_user_id, external_username,
    role, permissions, active, paired_at, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12
)
ON CONFLICT (connection_id, external_user_id) DO UPDATE SET
    user_id = EXCLUDED.user_id,
    external_username = EXCLUDED.external_username,
    role = EXCLUDED.role,
    permissions = EXCLUDED.permissions,
    active = EXCLUDED.active,
    paired_at = EXCLUDED.paired_at,
    updated_at = EXCLUDED.updated_at;

-- name: GetActiveChatAppIdentityByExternal :one
SELECT id, connection_id, user_id, provider, external_user_id, external_username,
       role, permissions, active, paired_at, created_at, updated_at
FROM chat_app_identities
WHERE connection_id = $1
  AND external_user_id = $2
  AND active = TRUE;

-- name: ListChatAppIdentitiesByConnection :many
SELECT id, connection_id, user_id, provider, external_user_id, external_username,
       role, permissions, active, paired_at, created_at, updated_at
FROM chat_app_identities
WHERE connection_id = $1
ORDER BY paired_at DESC;

-- name: DeleteChatAppIdentity :exec
DELETE FROM chat_app_identities
WHERE id = $1;
