package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"time"
)

func (bm *BackupManager) ApplyRestore(ctx context.Context, reviewed *RestoreTarget, progress func(string, string) error) error {
	if progress == nil {
		progress = func(string, string) error { return nil }
	}
	duration, err := bm.restoreTimeout(reviewed.RecordID)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()
	current, err := bm.PrepareRestore(ctx, reviewed.RecordID, reviewed.DatabaseID)
	if err != nil {
		return err
	}
	if current.Snapshot != reviewed.Snapshot {
		return fmt.Errorf("restore target or archive changed since review")
	}
	if err := progress("RESTORING", "Restore may overwrite target data. Interruption can leave partial data."); err != nil {
		return err
	}
	if current.VolumeName != "" {
		record, err := bm.store.GetBackupRecord(current.RecordID)
		if err != nil {
			return err
		}
		cfg, err := bm.store.GetBackupConfig(record.BackupConfigID)
		if err != nil {
			return err
		}
		resolved, release, err := bm.forConfig(ctx, cfg)
		if err != nil {
			return err
		}
		defer release()
		defer bm.clearRestoreProtection(context.Background(), current.RecordID, reviewed.ProtectedUntil)
		return resolved.restoreVolume(ctx, current.RecordID, current.VolumeName, current.SHA256)
	}
	record, err := bm.store.GetBackupRecord(current.RecordID)
	if err != nil {
		return err
	}
	nativeCfg, err := bm.store.GetBackupConfig(record.BackupConfigID)
	if err != nil {
		return err
	}
	if nativeCfg.ServiceID != "" && bm.isNativeService(ctx, nativeCfg.ServiceID) {
		if bm.nativeRestore == nil {
			return fmt.Errorf("native restore transport unavailable")
		}
		defer bm.clearRestoreProtection(context.Background(), current.RecordID, reviewed.ProtectedUntil)
		stream, _, err := bm.OpenBackupArchive(ctx, current.RecordID)
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(io.LimitReader(stream, 1024*1024*1024+1))
		closeErr := stream.Close()
		if readErr != nil {
			return readErr
		}
		if closeErr != nil {
			return closeErr
		}
		digest := sha256.Sum256(data)
		if hex.EncodeToString(digest[:]) != current.SHA256 {
			return fmt.Errorf("restore archive checksum changed")
		}
		if err := progress("RESTORING", "Restore may overwrite native data. Interruption can leave partial data."); err != nil {
			return err
		}
		if err := bm.nativeRestore(ctx, nativeCfg.ServiceID, bytes.NewReader(data)); err != nil {
			return err
		}
		return progress("VERIFIED", "Native data directory restored")
	}
	if current.Engine == "file" {
		defer bm.clearRestoreProtection(context.Background(), current.RecordID, reviewed.ProtectedUntil)
		stream, _, err := bm.OpenBackupArchive(ctx, current.RecordID)
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(io.LimitReader(stream, 1024*1024*1024+1))
		closeErr := stream.Close()
		if readErr != nil {
			return readErr
		}
		if closeErr != nil {
			return closeErr
		}
		digest := sha256.Sum256(data)
		if hex.EncodeToString(digest[:]) != current.SHA256 {
			return fmt.Errorf("restore archive checksum changed")
		}
		if err := progress("RESTORING", "Restore may overwrite target files. Interruption can leave partial data."); err != nil {
			return err
		}
		record, err := bm.store.GetBackupRecord(current.RecordID)
		if err != nil {
			return err
		}
		cfg, err := bm.store.GetBackupConfig(record.BackupConfigID)
		if err != nil {
			return err
		}
		resolved, release, err := bm.forConfig(ctx, cfg)
		if err != nil {
			return err
		}
		defer release()
		if err := resolved.restoreFile(ctx, cfg.FileSourcePath, data); err != nil {
			return err
		}
		return progress("VERIFIED", "File source restored")
	}
	if bm.volumeOperations != nil {
		release, err := bm.volumeOperations.AcquireVolume("codedock-db-data-" + current.DatabaseID)
		if err != nil {
			return err
		}
		defer release()
	}
	locked, err := bm.PrepareRestore(ctx, current.RecordID, current.DatabaseID)
	if err != nil {
		return err
	}
	if locked.Snapshot != reviewed.Snapshot {
		return fmt.Errorf("restore target changed before execution")
	}
	record, err = bm.store.GetBackupRecord(current.RecordID)
	if err != nil {
		return err
	}
	cfg, err := bm.store.GetBackupConfig(record.BackupConfigID)
	if err != nil {
		return err
	}
	copyConfig := *cfg
	copyConfig.DatabaseID = current.DatabaseID
	resolved, release, err := bm.forConfig(ctx, &copyConfig)
	if err != nil {
		return err
	}
	defer release()
	defer bm.clearRestoreProtection(context.Background(), current.RecordID, reviewed.ProtectedUntil)
	if resolved.dockerClient == nil {
		return fmt.Errorf("Docker runtime unavailable")
	}
	_, command, err := resolved.buildRestoreCommand(&copyConfig)
	if err != nil {
		return err
	}
	stream, _, err := resolved.OpenBackupArchive(ctx, current.RecordID)
	if err != nil {
		return err
	}
	data, readErr := io.ReadAll(io.LimitReader(stream, 1024*1024*1024+1))
	closeErr := stream.Close()
	if readErr != nil {
		return readErr
	}
	if closeErr != nil {
		return closeErr
	}
	digest := sha256.Sum256(data)
	if hex.EncodeToString(digest[:]) != current.SHA256 {
		return fmt.Errorf("restore archive checksum changed")
	}
	if err := resolved.executeRestore(ctx, current.ContainerID, command, data); err != nil {
		return err
	}
	if err := progress("VERIFYING", "Restore command succeeded; checking target runtime"); err != nil {
		return err
	}
	inspected, err := resolved.dockerClient.ContainerInspect(ctx, current.ContainerID)
	if err != nil {
		return err
	}
	if inspected.State == nil || !inspected.State.Running {
		return fmt.Errorf("restored database runtime is not running")
	}
	if inspected.State.Health != nil && inspected.State.Health.Status != "healthy" {
		return fmt.Errorf("restored database is not healthy")
	}
	return nil
}

func (bm *BackupManager) restoreTimeout(id string) (time.Duration, error) {
	record, err := bm.store.GetBackupRecord(id)
	if err != nil {
		return 0, err
	}
	cfg, err := bm.store.GetBackupConfig(record.BackupConfigID)
	if err != nil {
		return 0, err
	}
	seconds := cfg.Timeout
	if seconds <= 0 {
		seconds = 3600
	}
	if seconds > 86400 {
		seconds = 86400
	}
	return time.Duration(seconds) * time.Second, nil
}
