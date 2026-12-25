package audit

import (
	"context"
	"math"
	"testing"

	cdkdb "codedock/backend/database"
	"codedock/backend/internal/testdb"
)

func TestUpdateSettingsValidatesRetentionDaysBounds(t *testing.T) {
	repo := &AuditLogRepo{}
	for _, bad := range []int{-5, math.MaxInt32 + 1} {
		err := repo.UpdateSettings(context.Background(), &AuditSettings{
			OrganizationID: "org-1",
			Enabled:        true,
			RetentionDays:  bad,
		})
		if err == nil {
			t.Fatalf("expected error for retention days %d, got nil", bad)
		}
	}
}

func TestUpdateSettingsMergesOmittedRetentionDays(t *testing.T) {
	db := testdb.Open(t)
	if err := cdkdb.RunMigrations(db); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	repo := NewAuditLogRepo(db)
	ctx := context.Background()
	orgID := "org-audit-merge"
	_, err := db.ExecContext(ctx, `INSERT INTO organizations (id, name) VALUES ($1, 'Audit Merge Org') ON CONFLICT (id) DO NOTHING`, orgID)
	if err != nil {
		t.Fatalf("seed org: %v", err)
	}

	// First toggle with RetentionDays omitted (0) defaults to DefaultRetentionDays.
	req := &AuditSettings{OrganizationID: orgID, Enabled: false}
	if err := repo.UpdateSettings(ctx, req); err != nil {
		t.Fatalf("update settings default merge: %v", err)
	}
	if req.RetentionDays != DefaultRetentionDays {
		t.Fatalf("expected merged retention days %d, got %d", DefaultRetentionDays, req.RetentionDays)
	}
	got, err := repo.GetSettings(ctx, orgID)
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if got.Enabled || got.RetentionDays != DefaultRetentionDays {
		t.Fatalf("unexpected persisted settings: %+v", got)
	}

	// Explicit retention days update persists.
	if err := repo.UpdateSettings(ctx, &AuditSettings{OrganizationID: orgID, Enabled: false, RetentionDays: 30}); err != nil {
		t.Fatalf("update explicit retention: %v", err)
	}

	// Subsequent toggle with RetentionDays omitted (0) preserves existing 30 days.
	toggle := &AuditSettings{OrganizationID: orgID, Enabled: true}
	if err := repo.UpdateSettings(ctx, toggle); err != nil {
		t.Fatalf("toggle settings preserve merge: %v", err)
	}
	if toggle.RetentionDays != 30 {
		t.Fatalf("expected preserved retention days 30, got %d", toggle.RetentionDays)
	}
	got, err = repo.GetSettings(ctx, orgID)
	if err != nil {
		t.Fatalf("get settings after toggle: %v", err)
	}
	if !got.Enabled || got.RetentionDays != 30 {
		t.Fatalf("unexpected settings after toggle: %+v", got)
	}
}
