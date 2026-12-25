-- name: CountUsers :one
SELECT COUNT(*)
FROM users;

-- name: CreateUser :exec
INSERT INTO users (
    id, email, name, password_hash, role, is_active, email_verified,
    plan_type, stripe_customer_id, stripe_subscription_id, stripe_price_id,
    created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: GetUserByEmail :one
SELECT id, email, name, password_hash, role, is_active, email_verified, plan_type,
       stripe_customer_id, stripe_subscription_id, stripe_price_id,
       created_at, updated_at, last_login
FROM users
WHERE email = $1;

-- name: GetUserByStripeCustomerID :one
SELECT id, email, name, password_hash, role, is_active, email_verified, plan_type,
       stripe_customer_id, stripe_subscription_id, stripe_price_id,
       created_at, updated_at, last_login
FROM users
WHERE stripe_customer_id = $1;

-- name: GetUserByID :one
SELECT id, email, name, password_hash, role, is_active, email_verified, plan_type,
       stripe_customer_id, stripe_subscription_id, stripe_price_id,
       created_at, updated_at, last_login
FROM users
WHERE id = $1;

-- name: ListUsers :many
SELECT
    u.id, u.email, u.name, u.password_hash, u.role, u.is_active, u.email_verified, u.plan_type,
    u.stripe_customer_id, u.stripe_subscription_id, u.stripe_price_id,
    u.created_at, u.updated_at, u.last_login,
    (
        SELECT COUNT(*)
        FROM projects p
        WHERE p.organization_id IN (
            SELECT om.organization_id
            FROM organization_members om
            WHERE om.user_id = u.id
        )
    ) AS projects_count,
    (
        SELECT COUNT(*)
        FROM app_services s
        WHERE s.project_id IN (
            SELECT p2.id
            FROM projects p2
            WHERE p2.organization_id IN (
                SELECT om2.organization_id
                FROM organization_members om2
                WHERE om2.user_id = u.id
            )
        )
        AND s.status = 'running'
    ) AS services_count,
    (
        SELECT COUNT(*)
        FROM personal_access_tokens pat
        WHERE pat.user_id = u.id
    ) AS api_keys_count
FROM users u
ORDER BY u.created_at ASC
LIMIT $1 OFFSET $2;

-- name: UpdateUser :exec
UPDATE users
SET email = $1,
    name = $2,
    password_hash = $3,
    role = $4,
    is_active = $5,
    email_verified = $6,
    plan_type = $7,
    stripe_customer_id = $8,
    stripe_subscription_id = $9,
    stripe_price_id = $10,
    last_login = $11,
    updated_at = $12
WHERE id = $13;

-- name: DeleteUser :execrows
DELETE FROM users
WHERE id = $1;

-- name: CreatePersonalAccessToken :exec
INSERT INTO personal_access_tokens (
    id, user_id, name, token_hash, prefix, access_level,
    project_scope, allowed_projects, expires_at, created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: ListPersonalAccessTokensByUser :many
SELECT id, user_id, name, prefix, access_level, project_scope, allowed_projects, expires_at, created_at
FROM personal_access_tokens
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: DeletePersonalAccessToken :execrows
DELETE FROM personal_access_tokens
WHERE id = $1 AND user_id = $2;

-- Also used by auth/repository_oauth.go (OAuthRepo.GetUserTOTPSecret).
-- name: GetUserTOTPSecret :one
SELECT COALESCE(totp_secret, '')::text AS totp_secret,
       COALESCE(recovery_codes, '')::text AS recovery_codes
FROM users
WHERE id = $1;

-- name: FindFoundingAdmin :one
SELECT id, name, email, password_hash, role, plan_type, email_verified, totp_enabled, created_at, updated_at
FROM users
WHERE role = 'admin'
ORDER BY created_at ASC
LIMIT 1;

-- name: GetUserAppearance :one
SELECT appearance
FROM users
WHERE id = $1;

-- name: SetUserAppearance :execrows
UPDATE users
SET appearance = $1, updated_at = NOW()
WHERE id = $2;

-- name: GetPersonalAccessTokenByHash :one
SELECT id, user_id, name, token_hash, prefix, access_level, project_scope, allowed_projects, expires_at, created_at
FROM personal_access_tokens
WHERE token_hash = $1;

-- Resource-to-project lookup queries used by PersonalTokenResources.ProjectForResource.
-- name: GetProjectIDByOperationID :one
SELECT project_id
FROM operations
WHERE id = $1;

-- name: GetProjectIDByComposeStackID :one
SELECT project_id
FROM compose_stacks
WHERE id = $1;

-- name: GetProjectIDByID :one
SELECT id
FROM projects
WHERE id = $1;

-- name: GetProjectIDByServiceID :one
SELECT project_id
FROM app_services
WHERE id = $1;

-- name: GetProjectIDByEnvironmentID :one
SELECT project_id
FROM environments
WHERE id = $1;

-- name: GetProjectIDByDatabaseID :one
SELECT project_id
FROM databases
WHERE id = $1;

-- name: GetProjectIDByDeploymentID :one
SELECT project_id
FROM deployments
WHERE id = $1;

-- name: GetProjectIDByDomainID :one
SELECT COALESCE(d.project_id, a.project_id)::text AS project_id
FROM domains d
LEFT JOIN app_services a ON a.id = d.service_id
WHERE d.id = $1;

-- name: GetProjectIDByServiceVolumeID :one
SELECT a.project_id
FROM service_volumes v
JOIN app_services a ON a.id = v.service_id
WHERE v.id = $1;

-- name: GetProjectIDByRouteRuleID :one
SELECT a.project_id
FROM route_rules r
JOIN app_services a ON a.id = r.service_id
WHERE r.id = $1;

-- name: GetProjectIDByScheduledTaskID :one
SELECT a.project_id
FROM scheduled_tasks t
JOIN app_services a ON a.id = t.service_id
WHERE t.id = $1;

-- name: GetProjectIDByLogDrainID :one
SELECT a.project_id
FROM log_drains l
JOIN app_services a ON a.id = l.service_id
WHERE l.id = $1;

-- name: GetProjectIDByServiceWebhookID :one
SELECT a.project_id
FROM service_webhooks w
JOIN app_services a ON a.id = w.service_id
WHERE w.id = $1;

-- name: GetProjectIDByRegistryID :one
SELECT project_id
FROM registries
WHERE id = $1 AND project_id IS NOT NULL;

-- name: GetProjectIDByEnvVarID :one
SELECT project_id
FROM env_vars
WHERE id = $1;

-- name: GetProjectIDByBackupConfigID :one
SELECT COALESCE(a.project_id, d.project_id)::text AS project_id
FROM backup_configs b
LEFT JOIN app_services a ON a.id = b.service_id
LEFT JOIN databases d ON d.id = b.database_id
WHERE b.id = $1;

-- name: GetProjectIDByBackupRecordID :one
SELECT COALESCE(a.project_id, d.project_id)::text AS project_id
FROM backup_records r
JOIN backup_configs b ON b.id = r.backup_config_id
LEFT JOIN app_services a ON a.id = b.service_id
LEFT JOIN databases d ON d.id = b.database_id
WHERE r.id = $1;
