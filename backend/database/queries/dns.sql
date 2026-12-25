-- DNS Records (internal/dns/repository.go)

-- name: CreateDNSRecord :exec
INSERT INTO dns_records (id, domain_name, record_type, record_name, record_value, ttl, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetDNSRecordByID :one
SELECT id, domain_name, record_type, record_name, record_value, ttl, created_at, updated_at
FROM dns_records
WHERE id = $1;

-- name: ListAllDNSRecords :many
SELECT id, domain_name, record_type, record_name, record_value, ttl, created_at, updated_at
FROM dns_records
ORDER BY created_at ASC;

-- name: ListDNSRecordsByDomain :many
SELECT id, domain_name, record_type, record_name, record_value, ttl, created_at, updated_at
FROM dns_records
WHERE domain_name = $1
ORDER BY created_at ASC;

-- name: UpdateDNSRecord :exec
UPDATE dns_records
SET record_type = $1,
    record_name = $2,
    record_value = $3,
    ttl = $4,
    updated_at = $5
WHERE id = $6;

-- name: DeleteDNSRecord :exec
DELETE FROM dns_records
WHERE id = $1;

-- name: CreateDNSAuditLog :exec
INSERT INTO audit_logs (id, user_id, action, resource, ip_address, details, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- Ingress Connections & Hostnames (internal/dns/ingress/repository.go)

-- name: ListAllIngressConnections :many
SELECT id, server_id, credential_id, account_id, tunnel_id, name, connector, edge_port,
       managed_tunnel, default_for_domains, default_access_policy_id, status, error, created_at, updated_at
FROM ingress_connections;

-- name: ListIngressConnectionsByServer :many
SELECT id, server_id, credential_id, account_id, tunnel_id, name, connector, edge_port,
       managed_tunnel, default_for_domains, default_access_policy_id, status, error, created_at, updated_at
FROM ingress_connections
WHERE server_id = $1;

-- name: GetIngressConnectionByID :one
SELECT id, server_id, credential_id, account_id, tunnel_id, name, connector, edge_port,
       managed_tunnel, default_for_domains, default_access_policy_id, status, error, created_at, updated_at
FROM ingress_connections
WHERE id = $1;

-- name: UpsertIngressConnection :exec
INSERT INTO ingress_connections (
    id, server_id, credential_id, account_id, tunnel_id, name, connector, edge_port,
    managed_tunnel, default_for_domains, default_access_policy_id, status, error, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
ON CONFLICT (id) DO UPDATE SET
    server_id = EXCLUDED.server_id,
    credential_id = EXCLUDED.credential_id,
    account_id = EXCLUDED.account_id,
    tunnel_id = EXCLUDED.tunnel_id,
    name = EXCLUDED.name,
    connector = EXCLUDED.connector,
    edge_port = EXCLUDED.edge_port,
    managed_tunnel = EXCLUDED.managed_tunnel,
    default_for_domains = EXCLUDED.default_for_domains,
    default_access_policy_id = EXCLUDED.default_access_policy_id,
    status = EXCLUDED.status,
    error = EXCLUDED.error,
    updated_at = EXCLUDED.updated_at;

-- name: DeleteIngressConnection :exec
DELETE FROM ingress_connections
WHERE id = $1;

-- name: GetIngressHostnameByDomainID :one
SELECT id, domain_id, connection_id, hostname, access_policy_id, status, phase, error, updated_at
FROM ingress_hostnames
WHERE domain_id = $1;

-- name: UpsertIngressHostname :exec
INSERT INTO ingress_hostnames (id, domain_id, connection_id, hostname, access_policy_id, status, phase, error, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (id) DO UPDATE SET
    domain_id = EXCLUDED.domain_id,
    connection_id = EXCLUDED.connection_id,
    hostname = EXCLUDED.hostname,
    access_policy_id = EXCLUDED.access_policy_id,
    status = EXCLUDED.status,
    phase = EXCLUDED.phase,
    error = EXCLUDED.error,
    updated_at = EXCLUDED.updated_at;

-- name: DeleteIngressHostnameByDomainID :exec
DELETE FROM ingress_hostnames
WHERE domain_id = $1;
