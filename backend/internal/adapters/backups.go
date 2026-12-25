package adapters

import (
	"context"
	"fmt"

	"codedock/backend/internal/audit/operations"
	"codedock/backend/internal/backups"
	"codedock/backend/internal/backups/storage"
)

type BackupManagerAdapter struct {
	Manager *storage.BackupManager
}

var _ backups.Manager = (*BackupManagerAdapter)(nil)

func (a *BackupManagerAdapter) TriggerBackup(ctx context.Context, backupConfigID string) (*backups.BackupRecord, error) {
	if a.Manager == nil {
		return nil, fmt.Errorf("backup engine unavailable")
	}
	rec, err := a.Manager.TriggerBackup(ctx, backupConfigID)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, nil
	}
	return &backups.BackupRecord{
		ProtectedUntil:    rec.ProtectedUntil,
		ParentRecordID:    rec.ParentRecordID,
		SHA256:            rec.SHA256,
		VerifiedAt:        rec.VerifiedAt,
		ID:                rec.ID,
		BackupConfigID:    rec.BackupConfigID,
		DatabaseID:        rec.DatabaseID,
		S3DestinationID:   rec.S3DestinationID,
		SFTPDestinationID: rec.SFTPDestinationID,
		Status:            backups.RecordStatus(rec.Status),
		FilePath:          rec.FilePath,
		FileSizeBytes:     rec.FileSizeBytes,
		S3URL:             rec.S3URL,
		SFTPURL:           rec.SFTPURL,
		Logs:              rec.Logs,
		StartedAt:         rec.StartedAt,
		CompletedAt:       rec.CompletedAt,
	}, nil
}

func (a *BackupManagerAdapter) RestoreBackup(ctx context.Context, recordID string) error {
	if a.Manager == nil {
		return fmt.Errorf("backup engine unavailable")
	}
	return a.Manager.RestoreBackup(ctx, recordID)
}

func (a *BackupManagerAdapter) UnregisterBackup(backupConfigID string) {
	if a.Manager != nil {
		a.Manager.UnregisterBackup(backupConfigID)
	}
}

func (a *BackupManagerAdapter) GetDownloadURL(ctx context.Context, recordID string) (string, error) {
	if a.Manager == nil {
		return "", fmt.Errorf("backup engine unavailable")
	}
	return fmt.Sprintf("/api/backup-records/%s/download", recordID), nil
}

func (a *BackupManagerAdapter) DeleteBackupArtifacts(ctx context.Context, recordID string) error {
	if a.Manager == nil {
		return nil
	}
	return a.Manager.DeleteBackupRecord(ctx, recordID)
}

func (a *BackupManagerAdapter) PrepareRestore(ctx context.Context, id, databaseID string) (*backups.RestoreTarget, error) {
	if a.Manager == nil {
		return nil, fmt.Errorf("backup engine unavailable")
	}
	target, err := a.Manager.PrepareRestore(ctx, id, databaseID)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, nil
	}
	return &backups.RestoreTarget{
		RecordID:   target.RecordID,
		DatabaseID: target.DatabaseID,
		VolumeName: target.VolumeName,
		SHA256:     target.SHA256,
		Mode:       target.Mode,
		Snapshot:   target.Snapshot,
	}, nil
}

func (a *BackupManagerAdapter) ApplyDatabaseRestore(ctx context.Context, recordID, databaseID string, progress func(phase, log string) error) error {
	if a.Manager == nil {
		return fmt.Errorf("backup engine unavailable")
	}
	target, err := a.Manager.PrepareRestore(ctx, recordID, databaseID)
	if err != nil {
		return err
	}
	return a.Manager.ApplyRestore(ctx, target, progress)
}

func (a *BackupManagerAdapter) RestoreVolume(ctx context.Context, recordID, serverID, volumeName string) error {
	if a.Manager == nil {
		return fmt.Errorf("backup engine unavailable")
	}
	return a.Manager.RestoreVolume(ctx, recordID, volumeName)
}

func (a *BackupManagerAdapter) VolumeRestoreTarget(ctx context.Context, recordID string) (string, string, error) {
	if a.Manager == nil {
		return "", "", fmt.Errorf("backup engine unavailable")
	}
	target, err := a.Manager.ValidateVolumeRestore(ctx, recordID)
	if err != nil {
		return "", "", err
	}
	return target.ContainerID, target.VolumeName, nil
}

func (a *BackupManagerAdapter) CancelVolumeRestore(recordID string) error {
	if a.Manager == nil {
		return nil
	}
	a.Manager.CancelVolumeRestore(recordID)
	return nil
}

type BackupOperationsAdapter struct {
	Service *operations.OperationService
}

var _ backups.OperationsService = (*BackupOperationsAdapter)(nil)

func (a *BackupOperationsAdapter) Review(ctx context.Context, user, project, kind, target, payload, snapshot, effects string) (any, error) {
	if a.Service == nil {
		return nil, fmt.Errorf("operations service unavailable")
	}
	return a.Service.Review(ctx, user, project, kind, target, payload, snapshot, effects)
}

func (a *BackupOperationsAdapter) Apply(ctx context.Context, id, user, confirmation, snapshot string, runner func(ctx context.Context, progress func(phase, log string) error) error) error {
	if a.Service == nil {
		return fmt.Errorf("operations service unavailable")
	}
	return a.Service.Apply(ctx, id, user, confirmation, snapshot, func(runCtx context.Context, _ *operations.Operation, progress func(string, string) error) error {
		return runner(runCtx, progress)
	})
}

func (a *BackupOperationsAdapter) GetPayload(ctx context.Context, id string) (string, error) {
	if a.Service == nil {
		return "", fmt.Errorf("operations service unavailable")
	}
	op, err := a.Service.Get(ctx, id)
	if err != nil || op == nil {
		return "", err
	}
	return op.Payload, nil
}

func (a *BackupOperationsAdapter) Get(ctx context.Context, id string) (any, error) {
	if a.Service == nil {
		return nil, fmt.Errorf("operations service unavailable")
	}
	return a.Service.Get(ctx, id)
}

type BackupStoreAdapter struct {
	*EngineAdapter
}

func (a *BackupStoreAdapter) GetProject(id string) (*storage.ProjectConfig, error) {
	if a.EngineAdapter == nil || a.projectRepo == nil {
		return nil, nil
	}
	p, err := a.projectRepo.Get(context.Background(), id)
	if err != nil || p == nil {
		return nil, err
	}
	return &storage.ProjectConfig{
		ID:             p.ID,
		OrganizationID: p.OrganizationID,
		ServerID:       p.ServerID,
	}, nil
}

func (a *BackupStoreAdapter) ProtectRecord(ctx context.Context, id string, until int64) error {
	if a.EngineAdapter == nil || a.backupRepo == nil {
		return fmt.Errorf("backup repository unavailable")
	}
	p, ok := a.backupRepo.(interface {
		ProtectRecord(context.Context, string, int64) error
	})
	if !ok {
		return fmt.Errorf("record protection unavailable")
	}
	return p.ProtectRecord(ctx, id, until)
}

func (a *BackupStoreAdapter) ClearRestoreProtection(ctx context.Context, id string, before int64) error {
	if a.EngineAdapter == nil || a.backupRepo == nil {
		return nil
	}
	c, ok := a.backupRepo.(interface {
		ClearRestoreProtection(context.Context, string, int64) error
	})
	if !ok {
		return nil
	}
	return c.ClearRestoreProtection(ctx, id, before)
}
