-- +goose Up

CREATE TABLE IF NOT EXISTS domains (
    id TEXT PRIMARY KEY,
    owner_type TEXT NOT NULL DEFAULT 'project',
    project_id TEXT REFERENCES projects(id) ON DELETE CASCADE,
    service_id TEXT REFERENCES app_services(id) ON DELETE CASCADE,
    hostname TEXT NOT NULL UNIQUE,
    domain_name TEXT NOT NULL DEFAULT '',
    dns_provision_status TEXT NOT NULL DEFAULT 'pending',
    target_port INTEGER NOT NULL DEFAULT 80,
    target_path TEXT NOT NULL DEFAULT '/',
    domain_type TEXT NOT NULL DEFAULT 'custom',
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    redirect_to TEXT NOT NULL DEFAULT '',
    redirect_status INTEGER NOT NULL DEFAULT 301,
    external_ingress BOOLEAN NOT NULL DEFAULT FALSE,
    ssl_cert_status TEXT NOT NULL DEFAULT 'pending',
    dns_verification_status TEXT NOT NULL DEFAULT 'pending',
    dns_provider TEXT NOT NULL DEFAULT '',
    dns_provisioned_ip TEXT NOT NULL DEFAULT '',
    path_prefix TEXT NOT NULL DEFAULT '/',
    server_id TEXT REFERENCES servers(id) ON DELETE SET NULL,
    organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_domains_hostname ON domains(hostname);

CREATE INDEX IF NOT EXISTS idx_domains_project ON domains(project_id);

CREATE INDEX IF NOT EXISTS idx_domains_service ON domains(service_id);

CREATE TABLE IF NOT EXISTS route_rules (
    id TEXT PRIMARY KEY,
    service_id TEXT NOT NULL REFERENCES app_services(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    enabled INTEGER NOT NULL DEFAULT 1,
    rule_type TEXT NOT NULL,
    spec_json TEXT NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_route_rules_service ON route_rules(service_id);

CREATE TABLE IF NOT EXISTS route_protection (
    id TEXT PRIMARY KEY NOT NULL,
    enabled BOOLEAN DEFAULT true NOT NULL,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    hostname TEXT NOT NULL,
    secret TEXT,
    revision TEXT NOT NULL,
    applied_revision TEXT,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT route_protection_project_host UNIQUE (project_id, hostname),
    CONSTRAINT route_protection_hostname_unique UNIQUE (hostname)
);

CREATE TABLE IF NOT EXISTS dns_records (
    id TEXT PRIMARY KEY,
    domain_name TEXT NOT NULL,
    record_type TEXT NOT NULL,
    record_name TEXT NOT NULL,
    record_value TEXT NOT NULL,
    ttl INTEGER NOT NULL DEFAULT 3600,
    server_id TEXT REFERENCES servers(id) ON DELETE SET NULL,
    organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_dns_records_domain ON dns_records(domain_name);

CREATE TABLE IF NOT EXISTS ingress_connections (
    id VARCHAR(64) PRIMARY KEY,
    server_id VARCHAR(64) NOT NULL,
    credential_id VARCHAR(64) NOT NULL,
    account_id VARCHAR(64) NOT NULL,
    tunnel_id VARCHAR(64),
    name VARCHAR(255) NOT NULL,
    connector VARCHAR(64) NOT NULL DEFAULT 'managed',
    edge_port INT NOT NULL DEFAULT 80,
    managed_tunnel BOOLEAN NOT NULL DEFAULT TRUE,
    default_for_domains BOOLEAN NOT NULL DEFAULT FALSE,
    default_access_policy_id VARCHAR(64),
    status VARCHAR(64) NOT NULL DEFAULT 'ready',
    error TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS ingress_hostnames (
    id VARCHAR(64) PRIMARY KEY,
    domain_id VARCHAR(64),
    connection_id VARCHAR(64) NOT NULL REFERENCES ingress_connections(id) ON DELETE CASCADE,
    hostname VARCHAR(255) NOT NULL,
    access_policy_id VARCHAR(64),
    status VARCHAR(64) NOT NULL DEFAULT 'ready',
    phase VARCHAR(64) NOT NULL DEFAULT 'dns',
    error TEXT,
    ownership JSONB DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_ingress_hostnames_domain_id
    ON ingress_hostnames(domain_id) WHERE domain_id IS NOT NULL;

-- +goose Down
DROP TABLE IF EXISTS ingress_hostnames;
DROP TABLE IF EXISTS ingress_connections;
DROP TABLE IF EXISTS dns_records;
DROP TABLE IF EXISTS route_protection;
DROP TABLE IF EXISTS route_rules;
DROP TABLE IF EXISTS domains;
