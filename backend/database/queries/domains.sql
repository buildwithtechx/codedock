-- Domains (internal/domains/repository.go)

-- name: ListDomainsByService :many
SELECT id,
       service_id,
       domain_name,
       redirect_to,
       ssl_cert_status,
       path_prefix,
       COALESCE(dns_provision_status, 'pending') AS dns_provision_status,
       COALESCE(dns_provider, '') AS dns_provider,
       COALESCE(dns_provisioned_ip, '') AS dns_provisioned_ip,
       created_at,
       updated_at
FROM domains
WHERE service_id = $1
ORDER BY domain_name ASC;

-- name: ListAllDomains :many
SELECT id,
       service_id,
       domain_name,
       redirect_to,
       ssl_cert_status,
       path_prefix,
       COALESCE(dns_provision_status, 'pending') AS dns_provision_status,
       COALESCE(dns_provider, '') AS dns_provider,
       COALESCE(dns_provisioned_ip, '') AS dns_provisioned_ip,
       created_at,
       updated_at
FROM domains
ORDER BY domain_name ASC;

-- name: CreateDomain :exec
INSERT INTO domains (
    id, service_id, hostname, domain_name, redirect_to, ssl_cert_status, path_prefix,
    dns_provision_status, dns_provider, dns_provisioned_ip, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: UpdateDomainDNSProvisionStatus :exec
UPDATE domains
SET dns_provision_status = $1,
    dns_provider = $2,
    dns_provisioned_ip = $3,
    updated_at = $4
WHERE id = $5;

-- name: DeleteDomain :exec
DELETE FROM domains
WHERE id = $1;

-- name: GetDomainByID :one
SELECT id,
       service_id,
       domain_name,
       redirect_to,
       ssl_cert_status,
       path_prefix,
       COALESCE(dns_provision_status, 'pending') AS dns_provision_status,
       COALESCE(dns_provider, '') AS dns_provider,
       COALESCE(dns_provisioned_ip, '') AS dns_provisioned_ip,
       created_at,
       updated_at
FROM domains
WHERE id = $1;

-- name: BindUnassignedVerifiedDomainsToSingleService :exec
UPDATE domains
SET service_id = $1,
    updated_at = CURRENT_TIMESTAMP
WHERE project_id = $2
  AND (service_id = '' OR service_id IS NULL)
  AND (dns_verification_status = 'verified' OR dns_provision_status = 'provisioned');

-- Route Protection (internal/domains/repository_protection.go)

-- name: ListRouteProtectionsByProject :many
SELECT id, project_id, hostname, enabled, secret, revision, applied_revision, updated_at
FROM route_protection
WHERE project_id = $1
ORDER BY hostname ASC;

-- name: GetRouteProtection :one
SELECT id, project_id, hostname, enabled, secret, revision, applied_revision, updated_at
FROM route_protection
WHERE project_id = $1 AND hostname = $2;

-- name: GetRouteProtectionByHostname :one
SELECT id, project_id, hostname, enabled, secret, revision, applied_revision, updated_at
FROM route_protection
WHERE hostname = $1;

-- name: SaveRouteProtection :exec
INSERT INTO route_protection (id, project_id, hostname, enabled, secret, revision, applied_revision, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (project_id, hostname) DO UPDATE SET
    enabled = EXCLUDED.enabled,
    secret = COALESCE(EXCLUDED.secret, route_protection.secret),
    revision = EXCLUDED.revision,
    applied_revision = EXCLUDED.applied_revision,
    updated_at = EXCLUDED.updated_at;

-- name: MarkRouteProtectionApplied :exec
UPDATE route_protection
SET applied_revision = $1,
    updated_at = $2
WHERE project_id = $3 AND hostname = $4 AND revision = $1;

-- name: DeleteRouteProtection :exec
DELETE FROM route_protection
WHERE project_id = $1 AND hostname = $2;

-- Route Rules (internal/domains/repository_rules.go)

-- name: CreateRouteRule :exec
INSERT INTO route_rules (id, service_id, name, enabled, rule_type, spec_json, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetRouteRuleByID :one
SELECT id, service_id, name, enabled, rule_type, spec_json, created_at, updated_at
FROM route_rules
WHERE id = $1;

-- name: ListRouteRulesByService :many
SELECT id, service_id, name, enabled, rule_type, spec_json, created_at, updated_at
FROM route_rules
WHERE service_id = $1
ORDER BY created_at ASC;

-- name: DeleteRouteRule :exec
DELETE FROM route_rules
WHERE id = $1;
