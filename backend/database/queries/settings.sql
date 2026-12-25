-- Server settings (internal/settings/repository.go)

-- name: GetServerSettings :one
SELECT id, traefik_wildcard_ip, registration_enabled, registration_domain_allowlist,
       custom_dns_resolvers, dns_validation_enabled, ip_allowlist, mcp_server_enabled,
       default_wildcard_domain, panel_domain, site_name, public_ipv4, public_ipv6,
       show_sponsorship_popup, disable_two_step_confirmation, cloudflare_api_token,
       namecheap_api_user, namecheap_api_key, namecheap_client_ip, spaceship_api_key,
       spaceship_api_secret, update_check_cron, auto_update_enabled, telemetry_enabled,
       concurrent_builds, deployment_timeout, server_timezone, docker_cleanup_cron,
       disk_usage_threshold, disk_usage_cron, current_version, latest_version,
       last_update_check, proxy_error_page, updated_at
FROM server_settings
WHERE id = 'global'
LIMIT 1;

-- name: CreateServerSettings :exec
INSERT INTO server_settings (
    id, traefik_wildcard_ip, registration_enabled, registration_domain_allowlist,
    custom_dns_resolvers, dns_validation_enabled, ip_allowlist, mcp_server_enabled,
    default_wildcard_domain, panel_domain, site_name, public_ipv4, public_ipv6,
    show_sponsorship_popup, disable_two_step_confirmation, cloudflare_api_token,
    namecheap_api_user, namecheap_api_key, namecheap_client_ip, spaceship_api_key,
    spaceship_api_secret, update_check_cron, auto_update_enabled, telemetry_enabled,
    concurrent_builds, deployment_timeout, server_timezone, docker_cleanup_cron,
    disk_usage_threshold, disk_usage_cron, current_version, latest_version,
    last_update_check, proxy_error_page, updated_at
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
    $21, $22, $23, $24, $25, $26, $27, $28, $29, $30,
    $31, $32, $33, $34, $35
);

-- name: UpsertServerSettings :exec
INSERT INTO server_settings (
    id, traefik_wildcard_ip, registration_enabled, registration_domain_allowlist,
    custom_dns_resolvers, dns_validation_enabled, ip_allowlist, mcp_server_enabled,
    default_wildcard_domain, panel_domain, site_name, public_ipv4, public_ipv6,
    show_sponsorship_popup, disable_two_step_confirmation, cloudflare_api_token,
    namecheap_api_user, namecheap_api_key, namecheap_client_ip, spaceship_api_key,
    spaceship_api_secret, update_check_cron, auto_update_enabled, telemetry_enabled,
    concurrent_builds, deployment_timeout, server_timezone, docker_cleanup_cron,
    disk_usage_threshold, disk_usage_cron, current_version, latest_version,
    last_update_check, proxy_error_page, updated_at
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
    $21, $22, $23, $24, $25, $26, $27, $28, $29, $30,
    $31, $32, $33, $34, $35
)
ON CONFLICT (id) DO UPDATE SET
    traefik_wildcard_ip = EXCLUDED.traefik_wildcard_ip,
    registration_enabled = EXCLUDED.registration_enabled,
    registration_domain_allowlist = EXCLUDED.registration_domain_allowlist,
    custom_dns_resolvers = EXCLUDED.custom_dns_resolvers,
    dns_validation_enabled = EXCLUDED.dns_validation_enabled,
    ip_allowlist = EXCLUDED.ip_allowlist,
    mcp_server_enabled = EXCLUDED.mcp_server_enabled,
    default_wildcard_domain = EXCLUDED.default_wildcard_domain,
    panel_domain = EXCLUDED.panel_domain,
    site_name = EXCLUDED.site_name,
    public_ipv4 = EXCLUDED.public_ipv4,
    public_ipv6 = EXCLUDED.public_ipv6,
    show_sponsorship_popup = EXCLUDED.show_sponsorship_popup,
    disable_two_step_confirmation = EXCLUDED.disable_two_step_confirmation,
    cloudflare_api_token = EXCLUDED.cloudflare_api_token,
    namecheap_api_user = EXCLUDED.namecheap_api_user,
    namecheap_api_key = EXCLUDED.namecheap_api_key,
    namecheap_client_ip = EXCLUDED.namecheap_client_ip,
    spaceship_api_key = EXCLUDED.spaceship_api_key,
    spaceship_api_secret = EXCLUDED.spaceship_api_secret,
    update_check_cron = EXCLUDED.update_check_cron,
    auto_update_enabled = EXCLUDED.auto_update_enabled,
    telemetry_enabled = EXCLUDED.telemetry_enabled,
    concurrent_builds = EXCLUDED.concurrent_builds,
    deployment_timeout = EXCLUDED.deployment_timeout,
    server_timezone = EXCLUDED.server_timezone,
    docker_cleanup_cron = EXCLUDED.docker_cleanup_cron,
    disk_usage_threshold = EXCLUDED.disk_usage_threshold,
    disk_usage_cron = EXCLUDED.disk_usage_cron,
    current_version = EXCLUDED.current_version,
    latest_version = EXCLUDED.latest_version,
    last_update_check = EXCLUDED.last_update_check,
    proxy_error_page = EXCLUDED.proxy_error_page,
    updated_at = EXCLUDED.updated_at;

-- Matches actual schema columns git_url/git_branch (repository.go had stale repo_url/branch).
-- name: ListSettingsProjects :many
SELECT id, name, git_url, git_branch, status, updated_at
FROM projects
ORDER BY created_at DESC;

-- name: GetNotificationEmailFlags :one
SELECT COALESCE(smtp_enabled, FALSE)::boolean AS smtp_enabled,
       COALESCE(resend_enabled, FALSE)::boolean AS resend_enabled
FROM notification_settings
WHERE id = 'global'
LIMIT 1;

-- Self-hosted configuration (internal/settings/repository_self_hosted.go)

-- name: GetSelfHostedConfig :one
SELECT jwt_secret, refresh_secret, telemetry_salt, tls_email, wildcard_domain
FROM self_hosted_config
WHERE id = 'global';

-- name: UpsertSelfHostedConfig :exec
INSERT INTO self_hosted_config (
    id, jwt_secret, refresh_secret, telemetry_salt, tls_email, wildcard_domain, updated_at
)
VALUES ('global', $1, $2, $3, $4, $5, CURRENT_TIMESTAMP)
ON CONFLICT (id) DO UPDATE SET
    jwt_secret = EXCLUDED.jwt_secret,
    refresh_secret = EXCLUDED.refresh_secret,
    telemetry_salt = EXCLUDED.telemetry_salt,
    tls_email = EXCLUDED.tls_email,
    wildcard_domain = EXCLUDED.wildcard_domain,
    updated_at = CURRENT_TIMESTAMP;
