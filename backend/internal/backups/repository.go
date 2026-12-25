package backups

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"codedock/backend/internal/store"
)

type repo struct {
	db             *sqlx.DB
	queries        *store.Queries
	vault          Vault
	mu             sync.Mutex
	snapshotDumper func(ctx context.Context) ([]byte, error)
}

func NewRepository(db *sql.DB, v Vault) Repository {
	return &repo{db: sqlx.NewDb(db, "pgx"), queries: store.New(db), vault: v}
}

func (r *repo) CreateConfig(ctx context.Context, cfg *BackupConfig) error {
	if cfg.ID == "" {
		cfg.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	if cfg.CreatedAt == "" {
		cfg.CreatedAt = now.Format(time.RFC3339)
	}
	cfg.UpdatedAt = cfg.CreatedAt
	if cfg.Status == "" {
		cfg.Status = ConfigStatusActive
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 3600
	}
	if cfg.RetentionDays < 0 {
		cfg.RetentionDays = 0
	}
	if cfg.DbPassword != "" && r.vault != nil {
		enc, err := r.vault.Encrypt(cfg.DbPassword)
		if err != nil {
			return fmt.Errorf("failed to encrypt db password: %w", err)
		}
		cfg.DbPassword = enc
	}
	createdAt := parseTimeOr(cfg.CreatedAt, now)
	r.mu.Lock()
	defer r.mu.Unlock()
	err := r.queries.CreateBackupConfig(ctx, store.CreateBackupConfigParams{
		OwnerID: cfg.OwnerID, ProjectID: cfg.ProjectID, PreDeployment: cfg.PreDeployment, ID: cfg.ID,
		DatabaseID: nullableStr(cfg.DatabaseID), ServiceID: nullableStr(cfg.ServiceID), VolumeName: cfg.VolumeName,
		S3DestinationID: nullableStr(cfg.S3DestinationID), SftpDestinationID: nullableStr(cfg.SFTPDestinationID),
		ParentBatchID: nullableStr(cfg.ParentBatchID), Name: cfg.Name, Description: cfg.Description,
		DbUser: cfg.DbUser, DbPassword: cfg.DbPassword, BackupEnabled: cfg.BackupEnabled, S3Enabled: cfg.S3Enabled,
		SftpEnabled: sql.NullBool{Bool: cfg.SFTPEnabled, Valid: true}, Incremental: sql.NullBool{Bool: cfg.Incremental, Valid: true},
		DisableLocal: cfg.DisableLocal, QuiesceCommand: nullableStr(cfg.QuiesceCommand), UnquiesceCommand: nullableStr(cfg.UnquiesceCommand),
		CustomBackupCommand: nullableStr(cfg.CustomBackupCommand), CustomRestoreCommand: nullableStr(cfg.CustomRestoreCommand),
		FileSourcePath: nullableStr(cfg.FileSourcePath), Schedule: cfg.Schedule, Timezone: cfg.Timezone,
		Timeout: int32(cfg.Timeout), RetentionDays: int32(cfg.RetentionDays), MaxBackups: int32(cfg.MaxBackups),
		MaxStorageGb: int32(cfg.MaxStorageGB), Status: string(cfg.Status), CreatedAt: createdAt, UpdatedAt: createdAt,
	})
	if err != nil {
		return fmt.Errorf("failed to create backup config: %w", err)
	}
	cfg.DbPassword = "********"
	return nil
}

func (r *repo) UpdateConfig(ctx context.Context, cfg *BackupConfig) error {
	now := time.Now().UTC()
	cfg.UpdatedAt = now.Format(time.RFC3339)
	if cfg.Timeout == 0 {
		cfg.Timeout = 3600
	}
	if cfg.RetentionDays < 0 {
		cfg.RetentionDays = 0
	}
	pass := cfg.DbPassword
	if pass != "" && pass != "********" && r.vault != nil {
		enc, err := r.vault.Encrypt(pass)
		if err != nil {
			return fmt.Errorf("failed to encrypt db password: %w", err)
		}
		pass = enc
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	affected, err := r.queries.UpdateBackupConfig(ctx, store.UpdateBackupConfigParams{
		Name: cfg.Name, Description: cfg.Description, DbUser: cfg.DbUser, Column4: pass,
		BackupEnabled: cfg.BackupEnabled, S3Enabled: cfg.S3Enabled,
		SftpEnabled: sql.NullBool{Bool: cfg.SFTPEnabled, Valid: true}, Incremental: sql.NullBool{Bool: cfg.Incremental, Valid: true},
		DisableLocal: cfg.DisableLocal, QuiesceCommand: nullableStr(cfg.QuiesceCommand), UnquiesceCommand: nullableStr(cfg.UnquiesceCommand),
		CustomBackupCommand: nullableStr(cfg.CustomBackupCommand), CustomRestoreCommand: nullableStr(cfg.CustomRestoreCommand),
		FileSourcePath: nullableStr(cfg.FileSourcePath), Schedule: cfg.Schedule, Timezone: cfg.Timezone,
		Timeout: int32(cfg.Timeout), RetentionDays: int32(cfg.RetentionDays), MaxBackups: int32(cfg.MaxBackups),
		MaxStorageGb: int32(cfg.MaxStorageGB), Status: string(cfg.Status), UpdatedAt: now,
		S3DestinationID: nullableStr(cfg.S3DestinationID), SftpDestinationID: nullableStr(cfg.SFTPDestinationID),
		PreDeployment: cfg.PreDeployment, OwnerID: cfg.OwnerID, ID: cfg.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to update backup config: %w", err)
	}
	if affected == 0 {
		return ErrBackupConfigNotFound
	}
	cfg.DbPassword = "********"
	return nil
}

func (r *repo) GetConfigByID(ctx context.Context, id string) (*BackupConfig, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, err := r.queries.GetBackupConfigByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrBackupConfigNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get backup config %s: %w", id, err)
	}
	cfg := mapBackupConfigRow(store.ListBackupConfigsRow(row))
	if cfg.DbPassword != "" && r.vault != nil {
		dec, err := r.vault.Decrypt(cfg.DbPassword)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt db password: %w", err)
		}
		cfg.DbPassword = dec
	}
	return cfg, nil
}

func (r *repo) GetConfigByDatabaseID(ctx context.Context, dbID string) (*BackupConfig, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, err := r.queries.GetBackupConfigByDatabaseID(ctx, nullableStr(dbID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrBackupConfigNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get backup config for database %s: %w", dbID, err)
	}
	cfg := mapBackupConfigRow(store.ListBackupConfigsRow(row))
	if cfg.DbPassword != "" && r.vault != nil {
		dec, err := r.vault.Decrypt(cfg.DbPassword)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt db password: %w", err)
		}
		cfg.DbPassword = dec
	}
	return cfg, nil
}

func (r *repo) ListConfigs(ctx context.Context) ([]*BackupConfig, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.queries.ListBackupConfigs(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list backup configs: %w", err)
	}
	list := make([]*BackupConfig, 0, len(rows))
	for _, row := range rows {
		list = append(list, mapBackupConfigRow(row))
	}
	return list, nil
}

func (r *repo) ListAllActiveConfigs(ctx context.Context) ([]*BackupConfig, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.queries.ListActiveBackupConfigs(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list active backup configs: %w", err)
	}
	list := make([]*BackupConfig, 0, len(rows))
	for _, row := range rows {
		list = append(list, mapBackupConfigRow(store.ListBackupConfigsRow(row)))
	}
	return list, nil
}

func (r *repo) DeleteConfig(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	nowUnix := int32(time.Now().Unix())
	protected, err := r.queries.CountProtectedOrActiveBackupRecords(ctx, store.CountProtectedOrActiveBackupRecordsParams{
		BackupConfigID: id, ProtectedUntil: nowUnix,
	})
	if err != nil {
		return err
	}
	if protected > 0 {
		return fmt.Errorf("policy contains protected or active records; finish runs and remove protection before deleting")
	}
	affected, err := r.queries.DeleteBackupConfig(ctx, store.DeleteBackupConfigParams{ID: id, ProtectedUntil: nowUnix})
	if err != nil {
		return fmt.Errorf("failed to delete backup config: %w", err)
	}
	if affected == 0 {
		return ErrBackupConfigNotFound
	}
	return nil
}

func nullableStr(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func parseTimeOr(s string, fallback time.Time) time.Time {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t
	}
	return fallback
}

func mapBackupConfigRow(row store.ListBackupConfigsRow) *BackupConfig {
	return &BackupConfig{
		ID: row.ID, DatabaseID: row.DatabaseID, ServiceID: row.ServiceID, VolumeName: row.VolumeName,
		S3DestinationID: row.S3DestinationID, SFTPDestinationID: row.SftpDestinationID, ParentBatchID: row.ParentBatchID,
		Name: row.Name, Description: row.Description, DbUser: row.DbUser, DbPassword: row.DbPassword,
		BackupEnabled: row.BackupEnabled, S3Enabled: row.S3Enabled, SFTPEnabled: row.SftpEnabled, Incremental: row.Incremental,
		DisableLocal: row.DisableLocal, QuiesceCommand: row.QuiesceCommand, UnquiesceCommand: row.UnquiesceCommand,
		CustomBackupCommand: row.CustomBackupCommand, CustomRestoreCommand: row.CustomRestoreCommand, FileSourcePath: row.FileSourcePath,
		Schedule: row.Schedule, Timezone: row.Timezone, Timeout: int(row.Timeout), RetentionDays: int(row.RetentionDays),
		MaxBackups: int(row.MaxBackups), MaxStorageGB: int(row.MaxStorageGb), Status: ConfigStatus(row.Status),
		CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339), UpdatedAt: row.UpdatedAt.UTC().Format(time.RFC3339),
		PreDeployment: row.PreDeployment, OwnerID: row.OwnerID, ProjectID: row.ProjectID,
	}
}
