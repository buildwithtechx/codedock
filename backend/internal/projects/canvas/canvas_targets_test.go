package canvas

import (
	"context"
	"database/sql"
	"testing"

	cdkdb "codedock/backend/internal/db"
	"codedock/backend/internal/testdb"
)

type canvasTestEnvRepo struct{}

func (r *canvasTestEnvRepo) ListByProject(ctx context.Context, projectID string) ([]*EnvironmentConfig, error) {
	return nil, nil
}
func (r *canvasTestEnvRepo) GetDefaultByProject(ctx context.Context, projectID string) (*EnvironmentConfig, error) {
	return nil, nil
}

func openPGTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db := testdb.Open(t)
	if err := cdkdb.RunMigrations(db); err != nil {
		t.Fatalf("run migrations on canvas test db: %v", err)
	}
	return db
}

func TestCanvasSummariesResolveDeployTargets(t *testing.T) {
	db := openPGTestDB(t)
	ctx := context.Background()
	repo := NewCanvasRepo(db, &canvasTestEnvRepo{})
	if _, err := db.Exec(`INSERT INTO organizations (id, name) VALUES ('org-1', 'Acme')`); err != nil {
		t.Fatalf("seed organization: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO servers (id, organization_id, user_id, name, is_local) VALUES
		('srv-local', 'org-1', 'user-1', 'Local', TRUE),
		('srv-remote', 'org-1', 'user-1', 'Hetzner 1', FALSE)`); err != nil {
		t.Fatalf("seed servers: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO projects (id, organization_id, server_id, name, slug) VALUES
		('proj-local', 'org-1', NULL, 'Local project', 'local-project'),
		('proj-on-local-server', 'org-1', 'srv-local', 'Local server project', 'local-server-project'),
		('proj-remote', 'org-1', 'srv-remote', 'Remote project', 'remote-project')`); err != nil {
		t.Fatalf("seed projects: %v", err)
	}

	summaries, err := repo.ListCanvasSummaries(ctx, "org-1")
	if err != nil {
		t.Fatalf("list canvas summaries: %v", err)
	}
	byID := make(map[string]string, len(summaries))
	names := make(map[string]string, len(summaries))
	for _, summary := range summaries {
		byID[summary.ID] = summary.DeployTarget
		names[summary.ID] = summary.ServerName
	}
	if byID["proj-local"] != "local" || names["proj-local"] != "" {
		t.Fatalf("unassigned project target = %q name = %q, want local/empty", byID["proj-local"], names["proj-local"])
	}
	if byID["proj-on-local-server"] != "local" || names["proj-on-local-server"] != "" {
		t.Fatalf("local-server project target = %q name = %q, want local/empty", byID["proj-on-local-server"], names["proj-on-local-server"])
	}
	if byID["proj-remote"] != "server" || names["proj-remote"] != "Hetzner 1" {
		t.Fatalf("remote project target = %q name = %q, want server/Hetzner 1", byID["proj-remote"], names["proj-remote"])
	}

	single, err := repo.GetCanvasSummary(ctx, "proj-remote")
	if err != nil {
		t.Fatalf("get canvas summary: %v", err)
	}
	if single.DeployTarget != "server" || single.ServerName != "Hetzner 1" {
		t.Fatalf("single summary target = %q name = %q, want server/Hetzner 1", single.DeployTarget, single.ServerName)
	}
}
