package imports

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	cdkdb "codedock/backend/database"
	"codedock/backend/internal/testdb"
)

func TestDeleteSourceReportsConflictWhenSourceStillExists(t *testing.T) {
	db := testdb.Open(t)
	if err := cdkdb.RunMigrations(db); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	repo := NewMigrationRepository(db, nil)
	ctx := context.Background()

	orgID := "org-import-del"
	if _, err := db.ExecContext(ctx, `INSERT INTO organizations (id, name) VALUES ($1, 'Import Del Org') ON CONFLICT (id) DO NOTHING`, orgID); err != nil {
		t.Fatalf("seed org: %v", err)
	}

	// Missing source returns sql.ErrNoRows.
	if err := repo.DeleteSource(ctx, "src-does-not-exist"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows for missing source, got %v", err)
	}

	srcID := "src-concurrent-conflict"
	if err := repo.CreateSource(ctx, &MigrationSource{
		ID:             srcID,
		OrganizationID: orgID,
		Name:           "conflict-src",
		SSHHost:        "example.com",
		SSHPort:        22,
		SSHUser:        "root",
		SSHAuthMethod:  "key",
	}); err != nil {
		t.Fatalf("create source: %v", err)
	}

	// Simulate a concurrent run state change preventing DELETE from removing the row
	// while CountActiveMigrationRunsForSource subsequently observes 0 active runs.
	if _, err := db.ExecContext(ctx, `
		CREATE OR REPLACE FUNCTION skip_delete_conflict_src() RETURNS trigger AS $$
		BEGIN
			IF OLD.id = 'src-concurrent-conflict' THEN
				RETURN NULL;
			END IF;
			RETURN OLD;
		END;
		$$ LANGUAGE plpgsql;
		DROP TRIGGER IF EXISTS trg_skip_delete_conflict_src ON migration_sources;
		CREATE TRIGGER trg_skip_delete_conflict_src
			BEFORE DELETE ON migration_sources
			FOR EACH ROW EXECUTE FUNCTION skip_delete_conflict_src();
	`); err != nil {
		t.Fatalf("install trigger: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), `DROP TRIGGER IF EXISTS trg_skip_delete_conflict_src ON migration_sources; DROP FUNCTION IF EXISTS skip_delete_conflict_src();`)
	})

	err := repo.DeleteSource(ctx, srcID)
	if err == nil {
		t.Fatal("expected conflict error, got nil")
	}
	if errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected conflict error instead of sql.ErrNoRows, got %v", err)
	}
	if !strings.Contains(err.Error(), "concurrent run state change") {
		t.Fatalf("unexpected error message: %v", err)
	}
}
