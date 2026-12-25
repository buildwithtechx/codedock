package domains

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"codedock/backend/internal/store"

	"github.com/google/uuid"
)

type postgresRouteProtectionRepository struct {
	queries *store.Queries
}

func NewRouteProtectionRepository(db *sql.DB) RouteProtectionRepository {
	return &postgresRouteProtectionRepository{queries: store.New(db)}
}

func mapRouteProtection(
	id, projectID, hostname string,
	enabled bool,
	secret sql.NullString,
	revision string,
	appliedRevision sql.NullString,
	updatedAt time.Time,
) RouteProtection {
	rp := RouteProtection{
		ID:        id,
		ProjectID: projectID,
		Hostname:  hostname,
		Enabled:   enabled,
		Revision:  revision,
		UpdatedAt: updatedAt,
	}
	if secret.Valid {
		s := secret.String
		rp.Secret = &s
	}
	if appliedRevision.Valid {
		ar := appliedRevision.String
		rp.AppliedRevision = &ar
	}
	return rp
}

func (r *postgresRouteProtectionRepository) ListByProject(ctx context.Context, projectID string) ([]RouteProtection, error) {
	rows, err := r.queries.ListRouteProtectionsByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("list route protection: %w", err)
	}
	list := make([]RouteProtection, 0, len(rows))
	for _, row := range rows {
		list = append(list, mapRouteProtection(
			row.ID, row.ProjectID, row.Hostname, row.Enabled,
			row.Secret, row.Revision, row.AppliedRevision, row.UpdatedAt,
		))
	}
	return list, nil
}

func (r *postgresRouteProtectionRepository) Get(ctx context.Context, projectID, hostname string) (*RouteProtection, error) {
	row, err := r.queries.GetRouteProtection(ctx, store.GetRouteProtectionParams{
		ProjectID: projectID,
		Hostname:  hostname,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("scan route protection: %w", err)
	}
	rp := mapRouteProtection(
		row.ID, row.ProjectID, row.Hostname, row.Enabled,
		row.Secret, row.Revision, row.AppliedRevision, row.UpdatedAt,
	)
	return &rp, nil
}

func (r *postgresRouteProtectionRepository) GetByHostname(ctx context.Context, hostname string) (*RouteProtection, error) {
	row, err := r.queries.GetRouteProtectionByHostname(ctx, hostname)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("scan route protection: %w", err)
	}
	rp := mapRouteProtection(
		row.ID, row.ProjectID, row.Hostname, row.Enabled,
		row.Secret, row.Revision, row.AppliedRevision, row.UpdatedAt,
	)
	return &rp, nil
}

func (r *postgresRouteProtectionRepository) Save(ctx context.Context, rp *RouteProtection) error {
	if rp.ID == "" {
		rp.ID = uuid.NewString()
	}
	rp.UpdatedAt = time.Now().UTC()

	var secretVal sql.NullString
	if rp.Secret != nil && *rp.Secret != "" {
		secretVal = sql.NullString{String: *rp.Secret, Valid: true}
	}
	var appliedRev sql.NullString
	if rp.AppliedRevision != nil {
		appliedRev = sql.NullString{String: *rp.AppliedRevision, Valid: true}
	}

	err := r.queries.SaveRouteProtection(ctx, store.SaveRouteProtectionParams{
		ID:              rp.ID,
		ProjectID:       rp.ProjectID,
		Hostname:        rp.Hostname,
		Enabled:         rp.Enabled,
		Secret:          secretVal,
		Revision:        rp.Revision,
		AppliedRevision: appliedRev,
		UpdatedAt:       rp.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("save route protection: %w", err)
	}
	return nil
}

func (r *postgresRouteProtectionRepository) MarkApplied(ctx context.Context, projectID, hostname, revision string) error {
	err := r.queries.MarkRouteProtectionApplied(ctx, store.MarkRouteProtectionAppliedParams{
		AppliedRevision: sql.NullString{String: revision, Valid: true},
		UpdatedAt:       time.Now().UTC(),
		ProjectID:       projectID,
		Hostname:        hostname,
	})
	if err != nil {
		return fmt.Errorf("mark applied route protection: %w", err)
	}
	return nil
}

func (r *postgresRouteProtectionRepository) Delete(ctx context.Context, projectID, hostname string) error {
	err := r.queries.DeleteRouteProtection(ctx, store.DeleteRouteProtectionParams{
		ProjectID: projectID,
		Hostname:  hostname,
	})
	if err != nil {
		return fmt.Errorf("delete route protection: %w", err)
	}
	return nil
}
