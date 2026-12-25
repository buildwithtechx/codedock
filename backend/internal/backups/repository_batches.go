package backups

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
)

func (r *repo) Create(ctx context.Context, batch *BackupPolicyBatch) error {
	if batch.ID == "" {
		batch.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	batch.CreatedAt = now.Format(time.RFC3339)
	batch.UpdatedAt = batch.CreatedAt
	if batch.Status == "" {
		batch.Status = "active"
	}
	return r.queries.CreateBackupPolicyBatch(ctx, store.CreateBackupPolicyBatchParams{
		ID:          batch.ID,
		ProjectID:   batch.ProjectID,
		Name:        batch.Name,
		Description: batch.Description,
		Schedule:    batch.Schedule,
		Timezone:    batch.Timezone,
		Timeout:     int32(batch.Timeout),
		Status:      batch.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
}

func mapBackupPolicyBatch(row store.BackupPolicyBatch) BackupPolicyBatch {
	return BackupPolicyBatch{
		ID:          row.ID,
		ProjectID:   row.ProjectID,
		Name:        row.Name,
		Description: row.Description,
		Schedule:    row.Schedule,
		Timezone:    row.Timezone,
		Timeout:     int(row.Timeout),
		Status:      row.Status,
		CreatedAt:   row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   row.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (r *repo) Get(ctx context.Context, id string) (*BackupPolicyBatch, error) {
	row, err := r.queries.GetBackupPolicyBatchByID(ctx, id)
	if err != nil {
		return nil, err
	}
	batch := mapBackupPolicyBatch(row)
	return &batch, nil
}

func (r *repo) ListByProject(ctx context.Context, projectID string) ([]BackupPolicyBatch, error) {
	rows, err := r.queries.ListBackupPolicyBatchesByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	result := make([]BackupPolicyBatch, 0, len(rows))
	for _, row := range rows {
		result = append(result, mapBackupPolicyBatch(row))
	}
	return result, nil
}

func (r *repo) ListMembers(ctx context.Context, batchID string) ([]*BackupConfig, error) {
	rows, err := r.queries.ListBackupBatchMembers(ctx, nullableStr(batchID))
	if err != nil {
		return nil, err
	}
	list := make([]*BackupConfig, 0, len(rows))
	for _, row := range rows {
		list = append(list, mapBackupConfigRow(store.ListBackupConfigsRow(row)))
	}
	return list, nil
}

type sftpRepo struct {
	queries *store.Queries
}

func NewSFTPRepository(db *sql.DB) SFTPRepository {
	return &sftpRepo{queries: store.New(db)}
}

func (r *sftpRepo) Create(ctx context.Context, dest *SFTPDestination) error {
	if dest.ID == "" {
		dest.ID = uuid.NewString()
	}
	if dest.Port <= 0 {
		dest.Port = 22
	}
	now := time.Now().UTC()
	dest.CreatedAt = now.Format(time.RFC3339)
	return r.queries.CreateSFTPDestination(ctx, store.CreateSFTPDestinationParams{
		ID:             dest.ID,
		OrganizationID: nullableStr(dest.OrganizationID),
		ProjectID:      nullableStr(dest.ProjectID),
		Name:           dest.Name,
		Description:    dest.Description,
		Host:           dest.Host,
		Port:           int32(dest.Port),
		Username:       dest.Username,
		Password:       dest.Password,
		PrivateKey:     dest.PrivateKey,
		PathPrefix:     dest.PathPrefix,
		CreatedAt:      now,
	})
}

func mapSFTPDestination(row store.GetSFTPDestinationByIDRow) SFTPDestination {
	var lastVerifiedAt *string
	if row.LastVerifiedAt.Valid {
		formatted := row.LastVerifiedAt.Time.UTC().Format(time.RFC3339)
		lastVerifiedAt = &formatted
	}
	return SFTPDestination{
		ID:              row.ID,
		OrganizationID:  row.OrganizationID,
		ProjectID:       row.ProjectID,
		Name:            row.Name,
		Description:     row.Description,
		Host:            row.Host,
		Port:            int(row.Port),
		Username:        row.Username,
		Password:        row.Password,
		PrivateKey:      row.PrivateKey,
		PathPrefix:      row.PathPrefix,
		LastVerifiedAt:  lastVerifiedAt,
		LastVerifyError: row.LastVerifyError,
		CreatedAt:       row.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func (r *sftpRepo) Get(ctx context.Context, id string) (*SFTPDestination, error) {
	row, err := r.queries.GetSFTPDestinationByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSFTPDestinationNotFound
		}
		return nil, err
	}
	dest := mapSFTPDestination(row)
	return &dest, nil
}

func (r *sftpRepo) ListByProject(ctx context.Context, projectID string) ([]SFTPDestination, error) {
	rows, err := r.queries.ListSFTPDestinationsByProject(ctx, nullableStr(projectID))
	if err != nil {
		return nil, err
	}
	result := make([]SFTPDestination, 0, len(rows))
	for _, row := range rows {
		result = append(result, mapSFTPDestination(store.GetSFTPDestinationByIDRow(row)))
	}
	return result, nil
}

func (r *sftpRepo) Delete(ctx context.Context, id string) error {
	count, err := r.queries.DeleteSFTPDestination(ctx, id)
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("destination is referenced or missing")
	}
	return nil
}
