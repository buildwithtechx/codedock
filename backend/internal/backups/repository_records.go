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

func (r *repo) CreateRecord(ctx context.Context, rec *BackupRecord) error {
	if rec.ID == "" {
		rec.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	if rec.StartedAt == "" {
		rec.StartedAt = now.Format(time.RFC3339)
	}
	if rec.Status == "" {
		rec.Status = RecordStatusRunning
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	err := r.queries.CreateBackupRecord(ctx, store.CreateBackupRecordParams{
		ID:                rec.ID,
		BackupConfigID:    rec.BackupConfigID,
		DatabaseID:        nullableStr(rec.DatabaseID),
		S3DestinationID:   nullableStr(rec.S3DestinationID),
		SftpDestinationID: nullableStr(rec.SFTPDestinationID),
		ParentRecordID:    nullableStr(rec.ParentRecordID),
		Status:            string(rec.Status),
		FilePath:          rec.FilePath,
		FileSizeBytes:     int32(rec.FileSizeBytes),
		S3Url:             rec.S3URL,
		SftpUrl:           nullableStr(rec.SFTPURL),
		Logs:              rec.Logs,
		StartedAt:         nullTimeFromStr(rec.StartedAt),
		CompletedAt:       nullTimeFromStr(rec.CompletedAt),
	})
	if err != nil {
		return fmt.Errorf("failed to create backup record: %w", err)
	}
	return nil
}

func nullTimeFromStr(s string) sql.NullTime {
	if s == "" {
		return sql.NullTime{}
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return sql.NullTime{Time: t, Valid: true}
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return sql.NullTime{Time: t, Valid: true}
	}
	return sql.NullTime{}
}

func completedAtString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []byte:
		return string(t)
	case time.Time:
		return t.UTC().Format(time.RFC3339)
	default:
		return ""
	}
}

func mapBackupRecordRow(row store.GetBackupRecordByIDRow) *BackupRecord {
	var startedAt string
	if row.StartedAt.Valid {
		startedAt = row.StartedAt.Time.UTC().Format(time.RFC3339)
	}
	return &BackupRecord{
		ID:                row.ID,
		BackupConfigID:    row.BackupConfigID,
		DatabaseID:        row.DatabaseID,
		S3DestinationID:   row.S3DestinationID,
		SFTPDestinationID: row.SftpDestinationID,
		ParentRecordID:    row.ParentRecordID,
		Status:            RecordStatus(row.Status),
		FilePath:          row.FilePath,
		FileSizeBytes:     int64(row.FileSizeBytes),
		S3URL:             row.S3Url,
		SFTPURL:           row.SftpUrl,
		Logs:              row.Logs,
		StartedAt:         startedAt,
		CompletedAt:       completedAtString(row.CompletedAt),
		ProtectedUntil:    int64(row.ProtectedUntil),
		SHA256:            row.Sha256,
		VerifiedAt:        row.VerifiedAt,
	}
}

func (r *repo) ListRecordsByConfig(ctx context.Context, backupConfigID string) ([]*BackupRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.queries.ListBackupRecordsByConfig(ctx, backupConfigID)
	if err != nil {
		return nil, fmt.Errorf("failed to list backup records: %w", err)
	}
	list := make([]*BackupRecord, 0, len(rows))
	for _, row := range rows {
		list = append(list, mapBackupRecordRow(store.GetBackupRecordByIDRow(row)))
	}
	return list, nil
}

func (r *repo) ListRecordsByDatabase(ctx context.Context, databaseID string) ([]*BackupRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.queries.ListBackupRecordsByDatabase(ctx, nullableStr(databaseID))
	if err != nil {
		return nil, fmt.Errorf("failed to list backup records by database: %w", err)
	}
	list := make([]*BackupRecord, 0, len(rows))
	for _, row := range rows {
		list = append(list, mapBackupRecordRow(store.GetBackupRecordByIDRow(row)))
	}
	return list, nil
}

func (r *repo) ListAllRecords(ctx context.Context, limit int) ([]*BackupRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := r.queries.ListAllBackupRecords(ctx, int32(limit))
	if err != nil {
		return nil, fmt.Errorf("failed to list all backup records: %w", err)
	}
	list := make([]*BackupRecord, 0, len(rows))
	for _, row := range rows {
		list = append(list, mapBackupRecordRow(store.GetBackupRecordByIDRow(row)))
	}
	return list, nil
}

func (r *repo) GetRecordByID(ctx context.Context, id string) (*BackupRecord, error) {
	row, err := r.queries.GetBackupRecordByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBackupRecordNotFound
		}
		return nil, err
	}
	return mapBackupRecordRow(row), nil
}

func (r *repo) UpdateRecord(ctx context.Context, rec *BackupRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.queries.UpdateBackupRecord(ctx, store.UpdateBackupRecordParams{
		Sha256:            rec.SHA256,
		VerifiedAt:        rec.VerifiedAt,
		Status:            string(rec.Status),
		FilePath:          rec.FilePath,
		S3Url:             rec.S3URL,
		SftpUrl:           nullableStr(rec.SFTPURL),
		S3DestinationID:   nullableStr(rec.S3DestinationID),
		SftpDestinationID: nullableStr(rec.SFTPDestinationID),
		ParentRecordID:    nullableStr(rec.ParentRecordID),
		Logs:              rec.Logs,
		FileSizeBytes:     int32(rec.FileSizeBytes),
		CompletedAt:       nullTimeFromStr(rec.CompletedAt),
		ID:                rec.ID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrBackupRecordNotFound
	}
	return nil
}

func (r *repo) DeleteRecord(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	count, err := r.queries.DeleteBackupRecord(ctx, store.DeleteBackupRecordParams{
		ID:             id,
		ProtectedUntil: int32(time.Now().Unix()),
	})
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("record is protected, active or has not been claimed for deletion")
	}
	return nil
}

func (r *repo) ListRecordsByConfigs(ctx context.Context, configIDs []string, limit int) ([]*BackupRecord, error) {
	if len(configIDs) == 0 {
		return []*BackupRecord{}, nil
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.queries.ListBackupRecordsByConfigs(ctx, store.ListBackupRecordsByConfigsParams{
		Column1: configIDs,
		Limit:   int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("list accessible backup records: %w", err)
	}
	list := make([]*BackupRecord, 0, len(rows))
	for _, row := range rows {
		list = append(list, mapBackupRecordRow(store.GetBackupRecordByIDRow(row)))
	}
	return list, nil
}
