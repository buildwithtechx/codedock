package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"

	"codedock/backend/database/migrator"
	supervisor "codedock/backend/internal/databases/supervisor"
)

// RunMigrations applies all embedded goose SQL migrations against db using a
// Postgres session advisory lock so concurrent replicas cannot race.
func RunMigrations(db *sql.DB) error {
	ctx := context.Background()
	if err := bridgeLegacySchemaMigrations(ctx, db); err != nil {
		return err
	}
	sub, err := fs.Sub(MigrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("sub migrations fs: %w", err)
	}
	return migrator.New(db, sub).Up(ctx)
}

// legacyBaselineVersions correspond to snapshot migrations 20261225100001..20261225100013,
// whose tables were created by the pre-Goose legacy migrations 001..042.
// Migrations 20261225100014+ are new tables/alterations that Goose still applies.
var legacyBaselineVersions = []int64{
	20261225100001,
	20261225100002,
	20261225100003,
	20261225100004,
	20261225100005,
	20261225100006,
	20261225100007,
	20261225100008,
	20261225100009,
	20261225100010,
	20261225100011,
	20261225100012,
	20261225100013,
}

const (
	legacyBridgeLockID        = int64(20261225000001)
	legacyBaselineLastApplied = "042_server_settings_telemetry.sql"
)

func bridgeLegacySchemaMigrations(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin legacy migration bridge: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, legacyBridgeLockID); err != nil {
		return fmt.Errorf("lock legacy migration bridge: %w", err)
	}

	var hasGoose bool
	if err := tx.QueryRowContext(ctx, `SELECT to_regclass('public.goose_db_version') IS NOT NULL`).Scan(&hasGoose); err != nil {
		return fmt.Errorf("check goose_db_version: %w", err)
	}
	if hasGoose {
		return tx.Commit()
	}

	var hasLegacy bool
	if err := tx.QueryRowContext(ctx, `SELECT to_regclass('public.schema_migrations') IS NOT NULL`).Scan(&hasLegacy); err != nil {
		return fmt.Errorf("check schema_migrations: %w", err)
	}
	if !hasLegacy {
		return tx.Commit()
	}

	var legacyCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&legacyCount); err != nil {
		return fmt.Errorf("count schema_migrations: %w", err)
	}
	if legacyCount == 0 {
		return tx.Commit()
	}

	var hasBaseline bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE filename = $1)`, legacyBaselineLastApplied).Scan(&hasBaseline); err != nil {
		return fmt.Errorf("check legacy baseline migration: %w", err)
	}
	if !hasBaseline {
		return fmt.Errorf("legacy schema_migrations database is not at baseline %s; complete legacy migrations before upgrading to goose", legacyBaselineLastApplied)
	}

	requiredTables := []string{
		"users", "organizations", "servers", "projects", "deployments", "backup_records",
		"domains", "route_protection", "ingress_connections", "ingress_hostnames",
		"personal_access_tokens", "notification_device_tokens", "server_settings",
	}
	for _, table := range requiredTables {
		var exists bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = $1)`, table).Scan(&exists); err != nil {
			return fmt.Errorf("check legacy table %s: %w", table, err)
		}
		if !exists {
			return fmt.Errorf("legacy schema_migrations database is missing required baseline table %s", table)
		}
	}

	reconcile := []string{
		`ALTER TABLE projects ALTER COLUMN organization_id DROP NOT NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_personal_access_tokens_token_hash ON personal_access_tokens(token_hash)`,
		`DELETE FROM ingress_hostnames ih WHERE NOT EXISTS (SELECT 1 FROM ingress_connections ic WHERE ic.id = ih.connection_id)`,
		`DELETE FROM ingress_hostnames ih USING ingress_hostnames dup
			WHERE ih.domain_id IS NOT NULL AND ih.domain_id = dup.domain_id AND ih.ctid < dup.ctid`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_ingress_hostnames_domain_id ON ingress_hostnames(domain_id) WHERE domain_id IS NOT NULL`,
		`DELETE FROM route_protection rp USING route_protection dup
			WHERE rp.hostname = dup.hostname AND rp.ctid < dup.ctid`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_route_protection_hostname ON route_protection(hostname)`,
		`DO $$ BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint
				WHERE conname = 'fk_ingress_hostnames_connection_id'
			) THEN
				ALTER TABLE ingress_hostnames
					ADD CONSTRAINT fk_ingress_hostnames_connection_id
					FOREIGN KEY (connection_id) REFERENCES ingress_connections(id) ON DELETE CASCADE;
			END IF;
		END $$`,
		`DELETE FROM notification_device_tokens dt WHERE NOT EXISTS (SELECT 1 FROM users u WHERE u.id = dt.user_id)`,
		`DO $$ BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint
				WHERE conname = 'fk_notification_device_tokens_user_id'
			) THEN
				ALTER TABLE notification_device_tokens
					ADD CONSTRAINT fk_notification_device_tokens_user_id
					FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
			END IF;
		END $$`,
		`DO $$ BEGIN
			IF to_regclass('public.organization_members') IS NOT NULL THEN
				CREATE UNIQUE INDEX IF NOT EXISTS uq_org_members_pending_email
					ON organization_members(organization_id, lower(email))
					WHERE user_id IS NULL;
			END IF;
		END $$`,
		`DO $$ BEGIN
			IF to_regclass('public.project_tokens') IS NOT NULL THEN
				CREATE UNIQUE INDEX IF NOT EXISTS uq_project_tokens_token_hash
					ON project_tokens(token_hash);
			END IF;
		END $$`,
		`DO $$ BEGIN
			IF to_regclass('public.notification_defaults') IS NOT NULL
				AND NOT EXISTS (
					SELECT 1 FROM pg_constraint
					WHERE conname = 'fk_notification_defaults_organization_id'
				) THEN
				ALTER TABLE notification_defaults
					ADD CONSTRAINT fk_notification_defaults_organization_id
					FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE CASCADE;
			END IF;
		END $$`,
		`DO $$ BEGIN
			IF to_regclass('public.managed_providers') IS NOT NULL
				AND to_regclass('public.managed_servers') IS NOT NULL THEN
				IF NOT EXISTS (
					SELECT 1 FROM pg_constraint
					WHERE conname = 'uq_managed_providers_id_org'
				) THEN
					ALTER TABLE managed_providers
						ADD CONSTRAINT uq_managed_providers_id_org
						UNIQUE (id, organization_id);
				END IF;
				IF NOT EXISTS (
					SELECT 1 FROM pg_constraint
					WHERE conname = 'fk_managed_servers_credential_org'
				) THEN
					ALTER TABLE managed_servers
						ADD CONSTRAINT fk_managed_servers_credential_org
						FOREIGN KEY (credential_id, organization_id)
						REFERENCES managed_providers(id, organization_id) ON DELETE CASCADE;
				END IF;
			END IF;
		END $$`,
	}
	for _, stmt := range reconcile {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("reconcile legacy schema before goose upgrade: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx, `
		CREATE TABLE goose_db_version (
			id serial NOT NULL,
			version_id bigint NOT NULL,
			is_applied boolean NOT NULL,
			tstamp timestamp NULL DEFAULT now(),
			PRIMARY KEY (id)
		)
	`); err != nil {
		return fmt.Errorf("create goose_db_version: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO goose_db_version (version_id, is_applied) VALUES (0, TRUE)`); err != nil {
		return fmt.Errorf("seed goose_db_version baseline: %w", err)
	}
	for _, v := range legacyBaselineVersions {
		if _, err := tx.ExecContext(ctx, `INSERT INTO goose_db_version (version_id, is_applied) VALUES ($1, TRUE)`, v); err != nil {
			return fmt.Errorf("seed goose_db_version %d: %w", v, err)
		}
	}
	return tx.Commit()
}

// RunMigrationsFromFS applies SQL migrations from an arbitrary filesystem (used in tests).
func RunMigrationsFromFS(db *sql.DB, fsys fs.FS) error {
	return supervisor.RunMigrationsFromFS(db, fsys)
}

func SplitStatements(content string) []string {
	return supervisor.SplitStatements(content)
}

func schemaFiles(fsys fs.FS) ([]string, error) {
	return supervisor.SchemaFiles(fsys)
}

func fileChecksum(content []byte) string {
	return supervisor.FileChecksum(content)
}
