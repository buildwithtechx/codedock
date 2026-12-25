-- GitHub Apps (internal/git/repository_apps.go)

-- name: ListGithubApps :many
SELECT id, name, app_id, installation_id, client_id, client_secret, webhook_secret, private_key, is_public, created_at, updated_at
FROM github_apps;

-- name: GetGithubAppByID :one
SELECT id, name, app_id, installation_id, client_id, client_secret, webhook_secret, private_key, is_public, created_at, updated_at
FROM github_apps
WHERE id = $1;

-- name: UpsertGithubApp :exec
INSERT INTO github_apps (
    id, name, app_id, installation_id, client_id, client_secret,
    webhook_secret, private_key, is_public, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    app_id = EXCLUDED.app_id,
    installation_id = EXCLUDED.installation_id,
    client_id = EXCLUDED.client_id,
    client_secret = EXCLUDED.client_secret,
    webhook_secret = EXCLUDED.webhook_secret,
    private_key = EXCLUDED.private_key,
    is_public = EXCLUDED.is_public,
    updated_at = CURRENT_TIMESTAMP;

-- name: DeleteGithubApp :exec
DELETE FROM github_apps
WHERE id = $1;

-- PR Previews (internal/git/repository_previews.go)

-- name: CreatePRPreview :exec
INSERT INTO pr_previews (
    id, service_id, project_id, pr_number, branch, commit_hash,
    status, preview_domain, container_id, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: ListPRPreviewsByServiceAndPR :many
SELECT id, service_id, project_id, pr_number, branch, commit_hash, status, preview_domain, container_id, created_at, updated_at
FROM pr_previews
WHERE service_id = $1 AND pr_number = $2;

-- name: ListPRPreviewsByService :many
SELECT id, service_id, project_id, pr_number, branch, commit_hash, status, preview_domain, container_id, created_at, updated_at
FROM pr_previews
WHERE service_id = $1
ORDER BY created_at DESC;

-- name: UpdatePRPreview :exec
UPDATE pr_previews
SET status = $1,
    preview_domain = $2,
    container_id = $3,
    updated_at = $4
WHERE id = $5;

-- name: DeletePRPreview :exec
DELETE FROM pr_previews
WHERE id = $1;

-- User Git Providers (internal/git/repository_provider.go)

-- name: UpsertUserGitProvider :exec
INSERT INTO user_git_providers (
    id, user_id, provider, encrypted_access_token, account_name, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (user_id, provider) DO UPDATE SET
    encrypted_access_token = EXCLUDED.encrypted_access_token,
    account_name = EXCLUDED.account_name,
    updated_at = EXCLUDED.updated_at;

-- name: GetUserGitProvider :one
SELECT id, user_id, provider, encrypted_access_token, account_name, created_at, updated_at
FROM user_git_providers
WHERE user_id = $1 AND provider = $2;

-- name: GetAnyGitProviderByType :one
SELECT id, user_id, provider, encrypted_access_token, account_name, created_at, updated_at
FROM user_git_providers
WHERE provider = $1
LIMIT 1;

-- name: ListUserGitProviders :many
SELECT id, user_id, provider, encrypted_access_token, account_name, created_at, updated_at
FROM user_git_providers
WHERE user_id = $1;

-- name: DeleteUserGitProvider :exec
DELETE FROM user_git_providers
WHERE user_id = $1 AND provider = $2;

-- Webhook Deliveries (internal/git/repository_webhooks.go)

-- name: ClaimGithubWebhookDelivery :one
INSERT INTO webhook_deliveries (
    id, organization_id, project_id, source, hook_id, delivery_id, event,
    auth_result, outcome, action_ref, status_code, error, summary,
    client_ip, user_agent, duration_ms, received_at
)
VALUES (
    $1, $2, $3, 'github', $4, $5, $6,
    $7, $8, $9, $10, $11, $12,
    $13, $14, $15, NOW()
)
ON CONFLICT (source, delivery_id) WHERE source = 'github' AND delivery_id IS NOT NULL
DO NOTHING
RETURNING id;

-- name: RetryFailedGithubWebhookDelivery :one
UPDATE webhook_deliveries
SET outcome = 'received',
    processed_at = NULL,
    error = NULL,
    status_code = NULL,
    received_at = NOW()
WHERE source = 'github'
  AND delivery_id = $1
  AND event = $2
  AND outcome = 'failed'
  AND processed_at IS NOT NULL
RETURNING id, summary;

-- name: RecordWebhookDelivery :one
INSERT INTO webhook_deliveries (
    id, organization_id, project_id, source, hook_id, delivery_id, event,
    auth_result, outcome, action_ref, status_code, error, summary,
    client_ip, user_agent, duration_ms, received_at, processed_at
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12, $13,
    $14, $15, $16, NOW(), NOW()
)
RETURNING id;

-- name: MarkWebhookDeliveryProcessed :exec
UPDATE webhook_deliveries
SET outcome = $1,
    action_ref = $2,
    status_code = $3,
    error = $4,
    summary = $5,
    duration_ms = $6,
    processed_at = NOW()
WHERE id = $7;

-- name: ListWebhookDeliveriesByProject :many
SELECT id, organization_id, project_id, source, hook_id, delivery_id, event,
       auth_result, outcome, action_ref, status_code, error, summary,
       client_ip, user_agent, duration_ms, received_at, processed_at
FROM webhook_deliveries
WHERE project_id = $1
ORDER BY received_at DESC
LIMIT $2;

-- name: ListWebhookDeliveriesByProjectBefore :many
SELECT id, organization_id, project_id, source, hook_id, delivery_id, event,
       auth_result, outcome, action_ref, status_code, error, summary,
       client_ip, user_agent, duration_ms, received_at, processed_at
FROM webhook_deliveries
WHERE project_id = $1
  AND received_at < $2
ORDER BY received_at DESC
LIMIT $3;

-- name: PruneWebhookDeliveries :execrows
DELETE FROM webhook_deliveries
WHERE received_at < $1;
