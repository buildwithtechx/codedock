package database

import (
	"context"
	"io/fs"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"

	"codedock/backend/internal/testdb"
)

type pgColumnExpectation struct {
	table        string
	column       string
	dataType     string
	defaultValue string
}

func TestRunMigrationsPostgres(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `DROP SCHEMA public CASCADE`); err != nil {
		t.Fatalf("drop public schema: %v", err)
	}
	if _, err := db.ExecContext(ctx, `CREATE SCHEMA public`); err != nil {
		t.Fatalf("create public schema: %v", err)
	}
	if err := RunMigrations(db); err != nil {
		t.Fatalf("postgres migrations failed: %v", err)
	}
	entries, err := fs.Glob(MigrationsFS, "migrations/*.sql")
	if err != nil {
		t.Fatalf("failed to read schema migrations: %v", err)
	}
	expectedCount := len(entries)
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM goose_db_version WHERE version_id > 0 AND is_applied = TRUE`).Scan(&count); err != nil {
		t.Fatalf("count applied migrations: %v", err)
	}
	if count != expectedCount {
		t.Fatalf("expected %d applied migrations, got %d", expectedCount, count)
	}
	requiredTables := []string{
		"users", "projects", "environments", "app_services", "env_vars",
		"deployments", "managed_servers", "migration_runs", "traffic_buckets",
		"goose_db_version", "mail_servers",
		"action_workflows", "action_runs", "action_runners",
		"support_tickets", "support_messages",
	}
	for _, table := range requiredTables {
		var exists bool
		query := `SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = $1)`
		if err := db.QueryRowContext(ctx, query, table).Scan(&exists); err != nil {
			t.Fatalf("check table %s: %v", table, err)
		}
		if !exists {
			t.Fatalf("expected table %s to exist", table)
		}
	}
	for _, dropped := range []string{"project_apps", "service_vars"} {
		var exists bool
		query := `SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = $1)`
		if err := db.QueryRowContext(ctx, query, dropped).Scan(&exists); err != nil {
			t.Fatalf("check dropped table %s: %v", dropped, err)
		}
		if exists {
			t.Fatalf("expected legacy table %s to be absent", dropped)
		}
	}
	expectations := []pgColumnExpectation{
		{table: "deployments", column: "trigger", dataType: "text"},
		{table: "users", column: "is_active", dataType: "boolean", defaultValue: "true"},
		{table: "oauth_providers", column: "allow_signup", dataType: "boolean", defaultValue: "true"},
		{table: "attention_issues", column: "first_seen", dataType: "timestamp with time zone"},
	}
	for _, want := range expectations {
		var dataType, columnDefault string
		query := `SELECT data_type, COALESCE(column_default, '') FROM information_schema.columns WHERE table_schema = 'public' AND table_name = $1 AND column_name = $2`
		if err := db.QueryRowContext(ctx, query, want.table, want.column).Scan(&dataType, &columnDefault); err != nil {
			t.Fatalf("describe %s.%s: %v", want.table, want.column, err)
		}
		if dataType != want.dataType {
			t.Fatalf("expected %s.%s to be %s, got %s", want.table, want.column, want.dataType, dataType)
		}
		if want.defaultValue != "" && columnDefault != want.defaultValue && columnDefault != "now()" {
			t.Fatalf("expected %s.%s default %s, got %s", want.table, want.column, want.defaultValue, columnDefault)
		}
	}
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM goose_db_version WHERE version_id > 0 AND is_applied = TRUE`).Scan(&count); err != nil {
		t.Fatalf("recount applied migrations: %v", err)
	}
	if count != expectedCount {
		t.Fatalf("expected %d records after two runs, got %d", expectedCount, count)
	}
}

func TestRunMigrationsLegacyBridgePostgres(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatalf("reset public schema: %v", err)
	}
	legacySetup := []string{
		`CREATE TABLE schema_migrations (filename TEXT PRIMARY KEY, checksum TEXT NOT NULL, applied_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP)`,
		`INSERT INTO schema_migrations (filename, checksum) VALUES ('042_server_settings_telemetry.sql', 'legacy')`,
		`CREATE TABLE organizations (id TEXT PRIMARY KEY)`,
		`CREATE TABLE users (id TEXT PRIMARY KEY)`,
		`CREATE TABLE servers (id TEXT PRIMARY KEY)`,
		`CREATE TABLE projects (id TEXT PRIMARY KEY, organization_id TEXT NOT NULL)`,
		`CREATE TABLE deployments (id TEXT PRIMARY KEY)`,
		`CREATE TABLE backup_records (id TEXT PRIMARY KEY, file_size_bytes INTEGER NOT NULL DEFAULT 0, protected_until INTEGER NOT NULL DEFAULT 0)`,
		`CREATE TABLE domains (id TEXT PRIMARY KEY)`,
		`CREATE TABLE route_protection (id TEXT PRIMARY KEY, project_id TEXT NOT NULL, hostname TEXT NOT NULL)`,
		`CREATE TABLE ingress_connections (id VARCHAR(64) PRIMARY KEY)`,
		`CREATE TABLE ingress_hostnames (id VARCHAR(64) PRIMARY KEY, domain_id VARCHAR(64), connection_id VARCHAR(64) NOT NULL)`,
		`CREATE TABLE personal_access_tokens (id TEXT PRIMARY KEY, token_hash TEXT NOT NULL)`,
		`CREATE TABLE notification_device_tokens (id TEXT PRIMARY KEY, user_id TEXT NOT NULL DEFAULT '')`,
		`CREATE TABLE server_settings (id TEXT PRIMARY KEY)`,
	}
	for _, stmt := range legacySetup {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("setup legacy schema: %v", err)
		}
	}
	if err := RunMigrations(db); err != nil {
		t.Fatalf("legacy bridge migration failed: %v", err)
	}
	// Verify post-baseline migrations ran (e.g. backup_records widened to bigint and action_runs created).
	var dt string
	if err := db.QueryRowContext(ctx, `SELECT data_type FROM information_schema.columns WHERE table_schema='public' AND table_name='backup_records' AND column_name='file_size_bytes'`).Scan(&dt); err != nil {
		t.Fatalf("check backup_records.file_size_bytes: %v", err)
	}
	if dt != "bigint" {
		t.Fatalf("expected bigint after legacy upgrade, got %s", dt)
	}
	var nullable string
	if err := db.QueryRowContext(ctx, `SELECT is_nullable FROM information_schema.columns WHERE table_schema='public' AND table_name='projects' AND column_name='organization_id'`).Scan(&nullable); err != nil {
		t.Fatalf("check projects.organization_id: %v", err)
	}
	if nullable != "YES" {
		t.Fatalf("expected projects.organization_id to be nullable after bridge, got %s", nullable)
	}
	// Idempotent second run.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second run after legacy bridge failed: %v", err)
	}
}

func TestRunMigrationsLegacyBridgeRejectsIncompleteLegacyDB(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatalf("reset public schema: %v", err)
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE schema_migrations (filename TEXT PRIMARY KEY, checksum TEXT NOT NULL); INSERT INTO schema_migrations VALUES ('030_passkeys.sql', 'old')`); err != nil {
		t.Fatalf("setup incomplete legacy schema: %v", err)
	}
	if err := RunMigrations(db); err == nil {
		t.Fatal("expected error for incomplete legacy schema_migrations database")
	}
}

func TestBatchDSchemaConstraintsAndQueriesPostgres(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatalf("reset public schema: %v", err)
	}
	if err := RunMigrations(db); err != nil {
		t.Fatalf("migrations failed: %v", err)
	}

	// Seed base rows.
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("exec %q: %v", q, err)
		}
	}
	mustFail := func(desc, q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err == nil {
			t.Fatalf("expected failure for %s", desc)
		}
	}

	mustExec(`INSERT INTO users (id, email, password_hash) VALUES ('u1', 'u1@example.com', 'h')`)
	mustExec(`INSERT INTO organizations (id, name) VALUES ('org-member', 'Member Org'), ('org-owner', 'Owner Org')`)
	mustExec(`INSERT INTO organization_members (id, organization_id, user_id, permission, status, invited_at) VALUES
		('m1', 'org-member', 'u1', 'member', 'active', now() - interval '2 days'),
		('m2', 'org-owner', 'u1', 'owner', 'accepted', now() - interval '1 day')`)

	// 5055586083 & 5055586200: GetDefaultOrgIDForUser matches 'accepted' and orders by permission='owner'.
	var defaultOrg string
	if err := db.QueryRowContext(ctx, `SELECT organization_id FROM organization_members WHERE user_id='u1' AND status IN ('active','accepted') ORDER BY (permission='owner') DESC, invited_at ASC LIMIT 1`).Scan(&defaultOrg); err != nil {
		t.Fatalf("default org lookup: %v", err)
	}
	if defaultOrg != "org-owner" {
		t.Fatalf("expected org-owner, got %s", defaultOrg)
	}

	// 5055586054: projects.organization_id is nullable.
	mustExec(`INSERT INTO projects (id, organization_id, name, slug) VALUES ('p-unscoped', NULL, 'Unscoped', 'unscoped')`)
	mustExec(`INSERT INTO projects (id, organization_id, name, slug) VALUES ('p1', 'org-owner', 'P1', 'p1')`)
	mustExec(`INSERT INTO projects (id, organization_id, name, slug) VALUES ('p2', 'org-member', 'P2', 'p2')`)
	mustExec(`INSERT INTO environments (id, project_id, name) VALUES ('env1', 'p1', 'prod')`)

	// 5055586024: UpsertRefreshToken preserves revoked_at.
	mustExec(`INSERT INTO refresh_token_revocations (id, token_hash, user_id, expires_at, revoked_at) VALUES ('rt1', 'tokhash', 'u1', now() + interval '1 day', now())`)
	mustExec(`INSERT INTO refresh_token_revocations (id, token_hash, user_id, expires_at) VALUES ('rt2', 'tokhash', 'u1', now() + interval '2 days')
		ON CONFLICT (token_hash) DO UPDATE SET
			expires_at = CASE WHEN refresh_token_revocations.revoked_at IS NULL THEN GREATEST(refresh_token_revocations.expires_at, EXCLUDED.expires_at) ELSE refresh_token_revocations.expires_at END
		WHERE refresh_token_revocations.user_id = EXCLUDED.user_id AND refresh_token_revocations.revoked_at IS NULL`)
	var revoked bool
	if err := db.QueryRowContext(ctx, `SELECT revoked_at IS NOT NULL FROM refresh_token_revocations WHERE token_hash='tokhash'`).Scan(&revoked); err != nil || !revoked {
		t.Fatalf("expected revoked token to stay revoked, got revoked=%v err=%v", revoked, err)
	}

	// 5055586196: personal_access_tokens.token_hash is UNIQUE.
	mustExec(`INSERT INTO personal_access_tokens (id, user_id, name, token_hash, prefix) VALUES ('pat1', 'u1', 't1', 'phash', 'cd_')`)
	mustFail("duplicate pat token_hash", `INSERT INTO personal_access_tokens (id, user_id, name, token_hash, prefix) VALUES ('pat2', 'u1', 't2', 'phash', 'cd_')`)

	// 5055586036 & 5055586216: ingress_hostnames domain_id unique upsert and connection_id FK cascade.
	mustExec(`INSERT INTO ingress_connections (id, server_id, credential_id, account_id, name) VALUES ('ic1', 's1', 'c1', 'a1', 'conn1'), ('ic2', 's1', 'c1', 'a1', 'conn2')`)
	mustExec(`INSERT INTO ingress_hostnames (id, domain_id, connection_id, hostname) VALUES ('ih1', 'd1', 'ic1', 'a.example.com')`)
	mustExec(`INSERT INTO ingress_hostnames (id, domain_id, connection_id, hostname) VALUES ('ih2', 'd1', 'ic2', 'b.example.com')
		ON CONFLICT (domain_id) WHERE domain_id IS NOT NULL DO UPDATE SET connection_id = EXCLUDED.connection_id, hostname = EXCLUDED.hostname`)
	var ihCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ingress_hostnames WHERE domain_id='d1'`).Scan(&ihCount); err != nil || ihCount != 1 {
		t.Fatalf("expected 1 ingress_hostname for d1, got %d err=%v", ihCount, err)
	}
	mustExec(`DELETE FROM ingress_connections WHERE id='ic2'`)
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ingress_hostnames WHERE domain_id='d1'`).Scan(&ihCount); err != nil || ihCount != 0 {
		t.Fatalf("expected ingress_hostname to cascade delete, got %d err=%v", ihCount, err)
	}

	// 5055586142: route_protection.hostname is globally UNIQUE.
	mustExec(`INSERT INTO route_protection (id, project_id, hostname, revision) VALUES ('rp1', 'p1', 'app.example.com', 'r1')`)
	mustFail("duplicate route_protection hostname across projects", `INSERT INTO route_protection (id, project_id, hostname, revision) VALUES ('rp2', 'p2', 'app.example.com', 'r2')`)

	// 5055586206: action_runs UNIQUE (workflow_id, number).
	mustExec(`INSERT INTO action_workflows (id, project_id, name, created_at, updated_at) VALUES ('wf1', 'p1', 'ci', '2026-01-01', '2026-01-01')`)
	mustExec(`INSERT INTO action_runs (id, workflow_id, name, number, created_at, updated_at) VALUES ('ar1', 'wf1', 'ci', 1, '2026-01-01', '2026-01-01')`)
	mustFail("duplicate action_runs (workflow_id, number)", `INSERT INTO action_runs (id, workflow_id, name, number, created_at, updated_at) VALUES ('ar2', 'wf1', 'ci', 1, '2026-01-01', '2026-01-01')`)

	// 5055586131: action_commands composite FK (session_id, runner_id).
	mustExec(`INSERT INTO action_runners (id, name, created_at, updated_at) VALUES ('rA', 'A', '2026-01-01', '2026-01-01'), ('rB', 'B', '2026-01-01', '2026-01-01')`)
	mustExec(`INSERT INTO action_runner_sessions (id, runner_id, token_hash, expires_at) VALUES ('sessB', 'rB', 'th', now() + interval '1 hour')`)
	mustFail("cross-runner session lease", `INSERT INTO action_commands (id, runner_id, session_id, kind) VALUES ('cmd1', 'rA', 'sessB', 'run')`)
	mustExec(`INSERT INTO action_commands (id, runner_id, session_id, kind) VALUES ('cmd2', 'rB', 'sessB', 'run')`)
	mustExec(`DELETE FROM action_runner_sessions WHERE id='sessB'`)
	var nullSess bool
	if err := db.QueryRowContext(ctx, `SELECT session_id IS NULL AND runner_id = 'rB' FROM action_commands WHERE id='cmd2'`).Scan(&nullSess); err != nil || !nullSess {
		t.Fatalf("expected session_id nulled while preserving runner_id, got %v err=%v", nullSess, err)
	}

	// 5055586188: notification_device_tokens.user_id FK cascade.
	mustExec(`INSERT INTO users (id, email, password_hash) VALUES ('u-del', 'udel@example.com', 'h')`)
	mustExec(`INSERT INTO notification_device_tokens (id, user_id, token) VALUES ('dt1', 'u-del', 'expo-tok-1')`)
	mustExec(`DELETE FROM users WHERE id='u-del'`)
	var dtCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notification_device_tokens WHERE id='dt1'`).Scan(&dtCount); err != nil || dtCount != 0 {
		t.Fatalf("expected device token to cascade delete, got %d err=%v", dtCount, err)
	}

	// 5055586087: BACKING_UP blocks compose stack updates/claims.
	mustExec(`INSERT INTO compose_stacks (id, project_id, environment_id, name, encrypted_config, revision, status, updated_at) VALUES ('cs1', 'p1', 'env1', 'web', 'enc', 1, 'BACKING_UP', '2026-01-01')`)
	res, err := db.ExecContext(ctx, `UPDATE compose_stacks SET status='PREPARING' WHERE id='cs1' AND status NOT IN ('PREPARING','BACKING_UP','BUILDING','STARTING','READINESS')`)
	if err != nil {
		t.Fatalf("claim compose: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 0 {
		t.Fatalf("expected 0 rows affected when BACKING_UP, got %d", n)
	}
}
