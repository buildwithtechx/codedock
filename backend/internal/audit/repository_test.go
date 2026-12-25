package audit

import (
	"context"
	"math"
	"testing"
)

func TestUpdateSettingsValidatesRetentionDaysBounds(t *testing.T) {
	repo := &AuditLogRepo{}
	for _, bad := range []int{-5, 0, math.MaxInt32 + 1} {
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
