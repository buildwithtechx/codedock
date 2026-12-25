package git

import (
	"context"
	"database/sql"
	"errors"

	"codedock/backend/internal/store"
)

type prPreviewRepo struct {
	queries *store.Queries
}

func NewPRPreviewRepository(db *sql.DB) PRPreviewRepository {
	return &prPreviewRepo{queries: store.New(db)}
}

func mapPRPreview(row store.PrPreview) *PRPreview {
	return &PRPreview{
		ID:            row.ID,
		ServiceID:     row.ServiceID.String,
		ProjectID:     row.ProjectID.String,
		PRNumber:      int(row.PrNumber.Int32),
		Branch:        row.Branch.String,
		CommitHash:    row.CommitHash.String,
		Status:        row.Status.String,
		PreviewDomain: row.PreviewDomain.String,
		ContainerID:   row.ContainerID.String,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}
}

func (r *prPreviewRepo) Create(ctx context.Context, p *PRPreview) error {
	return r.queries.CreatePRPreview(ctx, store.CreatePRPreviewParams{
		ID:            p.ID,
		ServiceID:     sql.NullString{String: p.ServiceID, Valid: true},
		ProjectID:     sql.NullString{String: p.ProjectID, Valid: true},
		PrNumber:      sql.NullInt32{Int32: int32(p.PRNumber), Valid: true},
		Branch:        sql.NullString{String: p.Branch, Valid: true},
		CommitHash:    sql.NullString{String: p.CommitHash, Valid: true},
		Status:        sql.NullString{String: p.Status, Valid: true},
		PreviewDomain: sql.NullString{String: p.PreviewDomain, Valid: true},
		ContainerID:   sql.NullString{String: p.ContainerID, Valid: true},
		CreatedAt:     p.CreatedAt,
		UpdatedAt:     p.UpdatedAt,
	})
}

func (r *prPreviewRepo) GetByAppAndPR(ctx context.Context, appID string, prNumber int) ([]*PRPreview, error) {
	rows, err := r.queries.ListPRPreviewsByServiceAndPR(ctx, store.ListPRPreviewsByServiceAndPRParams{
		ServiceID: sql.NullString{String: appID, Valid: true},
		PrNumber:  sql.NullInt32{Int32: int32(prNumber), Valid: true},
	})
	if err != nil {
		return nil, err
	}
	previews := make([]*PRPreview, 0, len(rows))
	for _, row := range rows {
		previews = append(previews, mapPRPreview(row))
	}
	return previews, nil
}

func (r *prPreviewRepo) GetByApp(ctx context.Context, appID string) ([]*PRPreview, error) {
	rows, err := r.queries.ListPRPreviewsByService(ctx, sql.NullString{String: appID, Valid: true})
	if err != nil {
		return nil, err
	}
	previews := make([]*PRPreview, 0, len(rows))
	for _, row := range rows {
		previews = append(previews, mapPRPreview(row))
	}
	return previews, nil
}

func (r *prPreviewRepo) Update(ctx context.Context, p *PRPreview) error {
	return r.queries.UpdatePRPreview(ctx, store.UpdatePRPreviewParams{
		Status:        sql.NullString{String: p.Status, Valid: true},
		PreviewDomain: sql.NullString{String: p.PreviewDomain, Valid: true},
		ContainerID:   sql.NullString{String: p.ContainerID, Valid: true},
		UpdatedAt:     p.UpdatedAt,
		ID:            p.ID,
	})
}

func (r *prPreviewRepo) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("id is required")
	}
	return r.queries.DeletePRPreview(ctx, id)
}
