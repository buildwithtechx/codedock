package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"codedock/backend/internal/store"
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

func TestRound2DBConstraintsAndQueriesPostgres(t *testing.T) {
	db := testdb.Open(t)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatalf("reset public schema: %v", err)
	}
	if err := RunMigrations(db); err != nil {
		t.Fatalf("migrations failed: %v", err)
	}
	q := store.New(db)
	mustExec := func(stmt string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, stmt, args...); err != nil {
			t.Fatalf("exec %q: %v", stmt, err)
		}
	}
	mustFail := func(desc, stmt string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, stmt, args...); err == nil {
			t.Fatalf("expected failure for %s", desc)
		}
	}

	mustExec(`INSERT INTO users (id, email, password_hash) VALUES ('u1', 'u1@example.com', 'h'), ('u2', 'u2@example.com', 'h')`)
	mustExec(`INSERT INTO organizations (id, name) VALUES ('org1', 'Org 1'), ('org2', 'Org 2')`)
	mustExec(`INSERT INTO organization_members (id, organization_id, user_id, email, permission, status) VALUES
		('m1', 'org1', 'u1', 'u1@example.com', 'member', 'accepted'),
		('m2', 'org1', 'u2', 'u2@example.com', 'member', 'pending')`)
	mustExec(`INSERT INTO projects (id, organization_id, name, slug) VALUES ('p1', 'org1', 'P1', 'p1'), ('p2', 'org2', 'P2', 'p2')`)
	mustExec(`INSERT INTO environments (id, project_id, name) VALUES ('e1', 'p1', 'prod'), ('e2', 'p2', 'prod')`)
	mustExec(`INSERT INTO servers (id, organization_id, user_id, name) VALUES ('s1', 'org1', 'u1', 'S1')`)

	// 5055617269: DeleteRegistry enforces project_id.
	mustExec(`INSERT INTO registries (id, project_id, name, registry_url) VALUES ('reg1', 'p1', 'R1', 'https://r.io')`)
	if n, err := q.DeleteRegistry(ctx, store.DeleteRegistryParams{ID: "reg1", ProjectID: sql.NullString{String: "p2", Valid: true}}); err != nil || n != 0 {
		t.Fatalf("expected 0 deleted for wrong project, got n=%d err=%v", n, err)
	}
	if n, err := q.DeleteRegistry(ctx, store.DeleteRegistryParams{ID: "reg1", ProjectID: sql.NullString{String: "p1", Valid: true}}); err != nil || n != 1 {
		t.Fatalf("expected 1 deleted for matching project, got n=%d err=%v", n, err)
	}

	// 5055617272: GetDeploymentByIDForUser enforces membership.
	mustExec(`INSERT INTO deployments (id, organization_id, project_id, status) VALUES ('dep1', 'org1', 'p1', 'ready')`)
	if _, err := q.GetDeploymentByIDForUser(ctx, store.GetDeploymentByIDForUserParams{ID: "dep1", UserID: sql.NullString{String: "u2", Valid: true}}); err == nil {
		t.Fatal("expected pending member denied on GetDeploymentByIDForUser")
	}
	if _, err := q.GetDeploymentByIDForUser(ctx, store.GetDeploymentByIDForUserParams{ID: "dep1", UserID: sql.NullString{String: "u1", Valid: true}}); err != nil {
		t.Fatalf("expected accepted member allowed: %v", err)
	}
	if _, err := q.GetDeploymentByIDForUser(ctx, store.GetDeploymentByIDForUserParams{ID: "dep1", IsAdmin: true}); err != nil {
		t.Fatalf("expected admin allowed: %v", err)
	}

	// 5055617274 & 5055617421: CreateComposeStack checks env->project and Recover sets updated_at.
	n, err := q.CreateComposeStack(ctx, store.CreateComposeStackParams{
		ID: "cs-bad", ProjectID: "p1", EnvironmentID: "e2", Name: "bad", EncryptedConfig: "x", UpdatedAt: "2026-01-01T00:00:00Z",
	})
	if err != nil || n != 0 {
		t.Fatalf("expected 0 rows for cross-project env, got n=%d err=%v", n, err)
	}
	n, err = q.CreateComposeStack(ctx, store.CreateComposeStackParams{
		ID: "cs-ok", ProjectID: "p1", EnvironmentID: "e1", Name: "ok", EncryptedConfig: "x", UpdatedAt: "2026-01-01T00:00:00Z",
	})
	if err != nil || n != 1 {
		t.Fatalf("expected 1 row for valid env, got n=%d err=%v", n, err)
	}
	mustExec(`UPDATE compose_stacks SET status='BUILDING' WHERE id='cs-ok'`)
	if err := q.RecoverInterruptedComposeStacks(ctx, "2026-02-02T00:00:00Z"); err != nil {
		t.Fatalf("recover compose stacks: %v", err)
	}
	var updatedAt string
	if err := db.QueryRowContext(ctx, `SELECT updated_at FROM compose_stacks WHERE id='cs-ok'`).Scan(&updatedAt); err != nil || updatedAt != "2026-02-02T00:00:00Z" {
		t.Fatalf("expected updated_at bumped, got %q err=%v", updatedAt, err)
	}

	// 5055617283: managed_servers rejects cross-org credential.
	mustExec(`INSERT INTO managed_providers (id, organization_id, encrypted_token) VALUES ('prov1', 'org1', 'tok'), ('prov2', 'org2', 'tok')`)
	mustFail("cross-org managed_servers credential", `INSERT INTO managed_servers (server_id, organization_id, credential_id) VALUES ('s1', 'org1', 'prov2')`)
	mustExec(`INSERT INTO managed_servers (server_id, organization_id, credential_id) VALUES ('s1', 'org1', 'prov1')`)

	// 5055617291, 5055617463, 5055617469: mail queries.
	if _, err := q.GetMailOrgMemberPermission(ctx, store.GetMailOrgMemberPermissionParams{OrganizationID: "org1", UserID: sql.NullString{String: "u2", Valid: true}}); err == nil {
		t.Fatal("expected pending member rejected by GetMailOrgMemberPermission")
	}
	if perm, err := q.GetMailOrgMemberPermission(ctx, store.GetMailOrgMemberPermissionParams{OrganizationID: "org1", UserID: sql.NullString{String: "u1", Valid: true}}); err != nil || perm != "member" {
		t.Fatalf("expected member perm, got %q err=%v", perm, err)
	}
	if err := q.InsertMailAuditLog(ctx, store.InsertMailAuditLogParams{
		ID: "aud-m1", UserID: "u1", Action: "mail.test", Resource: "srv1", IpAddress: "127.0.0.1", Details: `{"k":"v"}`, CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("insert mail audit log: %v", err)
	}
	var auditDetails string
	if err := db.QueryRowContext(ctx, `SELECT details FROM audit_logs WHERE id='aud-m1'`).Scan(&auditDetails); err != nil || auditDetails != `{"k":"v"}` {
		t.Fatalf("expected audit details persisted, got %q err=%v", auditDetails, err)
	}
	now := time.Now().UTC()
	if err := q.CreateMailServer(ctx, store.CreateMailServerParams{
		ID: "ms1", OrganizationID: "org1", Domain: "mail.example.com", Hostname: "mx.example.com", MaildUrl: "https://mx.example.com", ApiToken: "t", CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("create mail server: %v", err)
	}
	msRow, err := q.GetMailServerByID(ctx, "ms1")
	if err != nil || msRow.Hostname != "mx.example.com" {
		t.Fatalf("expected hostname mx.example.com, got %q err=%v", msRow.Hostname, err)
	}

	// 5055617313: project_tokens.token_hash unique.
	mustExec(`INSERT INTO project_tokens (id, project_id, name, token_hash) VALUES ('pt1', 'p1', 't1', 'hash1')`)
	mustFail("duplicate project_tokens.token_hash", `INSERT INTO project_tokens (id, project_id, name, token_hash) VALUES ('pt2', 'p1', 't2', 'hash1')`)

	// 5055617318 & 5055617323: actions heartbeat & complete command.
	mustExec(`INSERT INTO action_runners (id, name, created_at, updated_at) VALUES ('r1', 'R1', '2026-01-01', '2026-01-01'), ('r2', 'R2', '2026-01-01', '2026-01-01')`)
	mustExec(`INSERT INTO action_runner_sessions (id, runner_id, token_hash, expires_at) VALUES ('sess1', 'r1', 'th1', now() + interval '1 hour'), ('sess2', 'r1', 'th2', now() + interval '1 hour')`)
	if n, err := q.HeartbeatActionRunnerSession(ctx, store.HeartbeatActionRunnerSessionParams{
		ID: "sess1", RunnerID: "r2", Status: "active", CapabilitiesJson: []byte(`{}`), LastHeartbeatAt: now, ExpiresAt: now.Add(time.Hour), UpdatedAt: now,
	}); err != nil || n != 0 {
		t.Fatalf("expected wrong runner heartbeat rejected, got n=%d err=%v", n, err)
	}
	if n, err := q.HeartbeatActionRunnerSession(ctx, store.HeartbeatActionRunnerSessionParams{
		ID: "sess1", RunnerID: "r1", Status: "active", CapabilitiesJson: []byte(`{}`), LastHeartbeatAt: now, ExpiresAt: now.Add(time.Hour), UpdatedAt: now,
	}); err != nil || n != 1 {
		t.Fatalf("expected matching runner heartbeat accepted, got n=%d err=%v", n, err)
	}
	mustExec(`INSERT INTO action_commands (id, runner_id, kind, status) VALUES ('cmd-p', 'r1', 'run', 'pending')`)
	if n, err := q.CompleteActionCommand(ctx, store.CompleteActionCommandParams{
		ID: "cmd-p", RunnerID: "r1", SessionID: sql.NullString{String: "sess1", Valid: true}, Status: "completed", ResultJson: []byte(`{}`), CompletedAt: sql.NullTime{Time: now, Valid: true},
	}); err != nil || n != 0 {
		t.Fatalf("expected unleased command completion rejected, got n=%d err=%v", n, err)
	}
	mustExec(`UPDATE action_commands SET status='leased', session_id='sess1' WHERE id='cmd-p'`)
	if n, err := q.CompleteActionCommand(ctx, store.CompleteActionCommandParams{
		ID: "cmd-p", RunnerID: "r1", SessionID: sql.NullString{String: "sess2", Valid: true}, Status: "completed", ResultJson: []byte(`{}`), CompletedAt: sql.NullTime{Time: now, Valid: true},
	}); err != nil || n != 0 {
		t.Fatalf("expected wrong session completion rejected, got n=%d err=%v", n, err)
	}
	if n, err := q.CompleteActionCommand(ctx, store.CompleteActionCommandParams{
		ID: "cmd-p", RunnerID: "r1", SessionID: sql.NullString{String: "sess1", Valid: true}, Status: "completed", ResultJson: []byte(`{}`), CompletedAt: sql.NullTime{Time: now, Valid: true},
	}); err != nil || n != 1 {
		t.Fatalf("expected leased matching session completion accepted, got n=%d err=%v", n, err)
	}

	// 5055617340: ListManagedWorkloadsByServer returns 101 sentinel.
	for i := 0; i < 105; i++ {
		mustExec(`INSERT INTO managed_workloads (id, server_id, name, unit_name, encrypted_command) VALUES ($1, 's1', 'w', $2, 'cmd')`,
			fmt.Sprintf("wl-%03d", i), fmt.Sprintf("u-%03d.service", i))
	}
	wls, err := q.ListManagedWorkloadsByServer(ctx, "s1")
	if err != nil || len(wls) != 101 {
		t.Fatalf("expected 101 sentinel rows, got len=%d err=%v", len(wls), err)
	}

	// 5055617345 & 5055617351: support message and ticket deterministic ordering.
	sameTime := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	mustExec(`INSERT INTO support_tickets (id, account_id, subject, message, created_at, updated_at) VALUES
		('t-a', 'u1', 'A', 'm', $1, $1), ('t-b', 'u1', 'B', 'm', $1, $1)`, sameTime)
	tickets, err := q.ListSupportTicketsByAccount(ctx, "u1")
	if err != nil || len(tickets) != 2 || tickets[0].ID != "t-b" || tickets[1].ID != "t-a" {
		t.Fatalf("expected deterministic DESC ticket order [t-b, t-a], got %+v err=%v", tickets, err)
	}
	mustExec(`INSERT INTO support_messages (id, ticket_id, author, body, created_at) VALUES
		('msg-b', 't-a', 'customer', 'b', $1), ('msg-a', 't-a', 'customer', 'a', $1)`, sameTime)
	msgs, err := q.ListSupportMessagesByTicket(ctx, "t-a")
	if err != nil || len(msgs) != 2 || msgs[0].ID != "msg-a" || msgs[1].ID != "msg-b" {
		t.Fatalf("expected deterministic ASC message order [msg-a, msg-b], got %+v err=%v", msgs, err)
	}

	// 5055617358: GetDatabaseCustomDNSResolvers reads 'global'.
	mustExec(`INSERT INTO server_settings (id, custom_dns_resolvers) VALUES ('global', '1.1.1.1')`)
	dns, err := q.GetDatabaseCustomDNSResolvers(ctx)
	if err != nil || dns != "1.1.1.1" {
		t.Fatalf("expected global dns 1.1.1.1, got %q err=%v", dns, err)
	}

	// 5055617383: notification_defaults.organization_id FK cascade.
	mustFail("orphan notification_defaults", `INSERT INTO notification_defaults (organization_id, category) VALUES ('missing-org', 'deploys')`)
	mustExec(`INSERT INTO notification_defaults (organization_id, category) VALUES ('org2', 'deploys')`)
	mustExec(`DELETE FROM organizations WHERE id='org2'`)
	var ndCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notification_defaults WHERE organization_id='org2'`).Scan(&ndCount); err != nil || ndCount != 0 {
		t.Fatalf("expected notification_defaults cascaded, got %d err=%v", ndCount, err)
	}

	// 5055617390: duplicate pending invite rejected case-insensitively.
	mustExec(`INSERT INTO organization_members (id, organization_id, user_id, email, status) VALUES ('inv1', 'org1', NULL, 'Alice@Example.com', 'pending')`)
	mustFail("duplicate pending invite", `INSERT INTO organization_members (id, organization_id, user_id, email, status) VALUES ('inv2', 'org1', NULL, 'alice@example.com', 'pending')`)

	// 5055617395: DeleteMigrationSource atomic check.
	mustExec(`INSERT INTO migration_sources (id, organization_id, name, ssh_host) VALUES ('src1', 'org1', 'S', '1.2.3.4')`)
	mustExec(`INSERT INTO migration_runs (id, organization_id, source_id, status) VALUES ('mr1', 'org1', 'src1', 'running')`)
	if n, err := q.DeleteMigrationSource(ctx, "src1"); err != nil || n != 0 {
		t.Fatalf("expected active run to block delete, got n=%d err=%v", n, err)
	}
	mustExec(`UPDATE migration_runs SET status='completed' WHERE id='mr1'`)
	if n, err := q.DeleteMigrationSource(ctx, "src1"); err != nil || n != 1 {
		t.Fatalf("expected completed run to allow delete, got n=%d err=%v", n, err)
	}

	// 5055617515 & 5055617531: redundant indexes removed.
	for _, idx := range []string{"idx_passkey_credentials_credential_id", "idx_domains_hostname"} {
		var exists bool
		if err := db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_indexes WHERE schemaname='public' AND indexname=$1)`, idx).Scan(&exists); err != nil {
			t.Fatalf("check index %s: %v", idx, err)
		}
		if exists {
			t.Fatalf("expected redundant index %s to be absent", idx)
		}
	}
}
