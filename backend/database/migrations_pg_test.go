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
