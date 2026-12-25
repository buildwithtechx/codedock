package deployments

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"

	"codedock/backend/internal/databases"
	compose "codedock/backend/internal/docker"
	"codedock/backend/internal/utils"
)

func resolveImportDiskTarget(ctx context.Context, cli *client.Client, volumeName, fallbackDir string) string {
	if cli != nil && volumeName != "" {
		if vol, err := cli.VolumeInspect(ctx, volumeName); err == nil && vol.Mountpoint != "" {
			if _, statErr := os.Stat(vol.Mountpoint); statErr == nil {
				return vol.Mountpoint
			}
		}
	}
	if fallbackDir != "" {
		return fallbackDir
	}
	return os.TempDir()
}

func checkImportDiskSpace(targetDir string, sourceBytes uint64) error {
	const minFreeBytes = uint64(1 << 30) // 1 GiB minimum headroom
	required := minFreeBytes
	if sourceBytes > 0 {
		required = sourceBytes*2 + minFreeBytes
	}
	var stat syscall.Statfs_t
	target := targetDir
	if target == "" {
		target = os.TempDir()
	}
	if err := syscall.Statfs(target, &stat); err != nil {
		return nil // non-fatal on filesystems without statfs support
	}
	available := stat.Bavail * uint64(stat.Bsize)
	if available < required {
		return fmt.Errorf("insufficient disk space for database import: need %d bytes free, have %d bytes", required, available)
	}
	return nil
}

func parseRedisUsedMemory(info string) (uint64, bool) {
	for _, line := range strings.Split(info, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "used_memory:") {
			raw := strings.TrimPrefix(line, "used_memory:")
			n, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
			if err == nil && n > 0 {
				return n, true
			}
		}
	}
	return 0, false
}

func estimateImportSourceSize(ctx context.Context, cli *client.Client, containerName string, dbConfig *databases.Database, sourceURL string) (uint64, error) {
	if info, err := os.Stat(sourceURL); err == nil && info.Size() > 0 {
		return uint64(info.Size()), nil
	}
	if cli == nil {
		return 0, fmt.Errorf("cannot determine remote import size: docker client unavailable")
	}
	var cmd []string
	engine := strings.ToLower(string(dbConfig.Engine))
	switch engine {
	case "postgres":
		cmd = []string{"psql", sourceURL, "-tAc", "SELECT pg_database_size(current_database())"}
	case "redis":
		cmd = []string{"redis-cli", "-u", sourceURL, "INFO", "memory"}
	default:
		return 0, fmt.Errorf("data import not supported for engine %s", dbConfig.Engine)
	}
	res, err := compose.ExecContainer(ctx, cli, containerName, cmd, "", 64*1024)
	if err != nil {
		return 0, fmt.Errorf("failed to determine remote %s database size: %w", engine, err)
	}
	if res.ExitCode != 0 {
		return 0, fmt.Errorf("failed to determine remote %s database size (exit code %d): %s", engine, res.ExitCode, strings.TrimSpace(res.Stderr))
	}
	switch engine {
	case "postgres":
		size, err := strconv.ParseUint(strings.TrimSpace(res.Stdout), 10, 64)
		if err != nil || size == 0 {
			return 0, fmt.Errorf("could not parse remote postgres database size")
		}
		return size, nil
	case "redis":
		size, ok := parseRedisUsedMemory(res.Stdout)
		if !ok {
			return 0, fmt.Errorf("could not determine remote redis database memory usage")
		}
		return size, nil
	default:
		return 0, fmt.Errorf("data import not supported for engine %s", dbConfig.Engine)
	}
}

func (d *DatabaseDeployer) ImportData(ctx context.Context, dbConfig *databases.Database, sourceURL string) error {
	if d.dockerClient == nil {
		return fmt.Errorf("docker daemon connection is not available")
	}
	release, err := d.acquireVolume(dbConfig.ID)
	if err != nil {
		return err
	}
	defer release()
	if utils.IsDryRun() {
		return nil
	}

	containerName := utils.NormalizeContainerName(fmt.Sprintf("codedock-db-%s", dbConfig.Name))
	sourceBytes, err := estimateImportSourceSize(ctx, d.dockerClient, containerName, dbConfig, sourceURL)
	if err != nil {
		return err
	}
	volumeName := fmt.Sprintf("codedock-db-data-%s", dbConfig.ID)
	diskTarget := resolveImportDiskTarget(ctx, d.dockerClient, volumeName, utils.GetDataDir())
	if err := checkImportDiskSpace(diskTarget, sourceBytes); err != nil {
		return err
	}

	switch strings.ToLower(string(dbConfig.Engine)) {
	case "postgres":
		cmd := fmt.Sprintf("pg_dump -Fc \"%s\" | pg_restore -U %s -d %s -1", sourceURL, dbConfig.Username, dbConfig.DatabaseName)
		execConfig := container.ExecOptions{
			Cmd:          []string{"sh", "-c", cmd},
			AttachStderr: true,
			AttachStdout: true,
		}
		execID, err := d.dockerClient.ContainerExecCreate(ctx, containerName, execConfig)
		if err != nil {
			return fmt.Errorf("failed to create exec for pg_dump: %w", err)
		}
		err = d.dockerClient.ContainerExecStart(ctx, execID.ID, container.ExecStartOptions{})
		if err != nil {
			return fmt.Errorf("failed to start exec for pg_dump: %w", err)
		}
		for {
			inspect, err := d.dockerClient.ContainerExecInspect(ctx, execID.ID)
			if err != nil {
				return fmt.Errorf("failed to inspect exec: %w", err)
			}
			if !inspect.Running {
				if inspect.ExitCode != 0 {
					return fmt.Errorf("pg_dump/restore failed with exit code %d", inspect.ExitCode)
				}
				break
			}
			time.Sleep(1 * time.Second)
		}
		return nil

	case "redis":
		cmd := fmt.Sprintf("redis-cli -u \"%s\" --rdb /data/dump.rdb", sourceURL)
		execConfig := container.ExecOptions{
			Cmd:          []string{"sh", "-c", cmd},
			AttachStderr: true,
			AttachStdout: true,
		}
		execID, err := d.dockerClient.ContainerExecCreate(ctx, containerName, execConfig)
		if err != nil {
			return fmt.Errorf("failed to create exec for redis-cli: %w", err)
		}
		err = d.dockerClient.ContainerExecStart(ctx, execID.ID, container.ExecStartOptions{})
		if err != nil {
			return fmt.Errorf("failed to start exec for redis-cli: %w", err)
		}
		for {
			inspect, err := d.dockerClient.ContainerExecInspect(ctx, execID.ID)
			if err != nil {
				return fmt.Errorf("failed to inspect exec: %w", err)
			}
			if !inspect.Running {
				if inspect.ExitCode != 0 {
					return fmt.Errorf("redis-cli failed with exit code %d", inspect.ExitCode)
				}
				break
			}
			time.Sleep(1 * time.Second)
		}
		return d.dockerClient.ContainerRestart(ctx, containerName, container.StopOptions{})

	default:
		return fmt.Errorf("data import not supported for engine %s", dbConfig.Engine)
	}
}
