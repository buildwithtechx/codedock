-- name: CreateMailServer :exec
INSERT INTO mail_servers (
    id, organization_id, server_id, domain, hostname, maild_url, webmail_url,
    api_token, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10
);

-- name: GetMailServerByID :one
SELECT id, organization_id, server_id, domain, hostname, maild_url, webmail_url, api_token, created_at, updated_at
FROM mail_servers
WHERE id = $1;

-- name: ListMailServersByOrganization :many
SELECT id, organization_id, server_id, domain, hostname, maild_url, webmail_url, api_token, created_at, updated_at
FROM mail_servers
WHERE organization_id = $1
ORDER BY domain;

-- name: DeleteMailServer :execrows
DELETE FROM mail_servers
WHERE id = $1;

-- name: GetMailOrgMemberPermission :one
SELECT permission
FROM organization_members
WHERE organization_id = $1 AND user_id = $2 AND status IN ('active', 'accepted');

-- name: InsertMailAuditLog :exec
INSERT INTO audit_logs (id, user_id, action, resource, ip_address, details, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetDefaultOrgIDForUser :one
SELECT organization_id
FROM organization_members
WHERE user_id = $1 AND status IN ('active', 'accepted')
ORDER BY (permission = 'owner') DESC, invited_at ASC
LIMIT 1;
