package listeners

import (
	"context"
	"fmt"
	"os"
	"strings"

	"codedock/backend/configs"
	"codedock/backend/internal/adapters"
	backupmodule "codedock/backend/internal/backups"
	backup "codedock/backend/internal/backups/storage"
	deploy "codedock/backend/internal/deployments"
	modmonitoring "codedock/backend/internal/monitoring"
	"codedock/backend/internal/monitoring/observability"
	notifications "codedock/backend/internal/notifications/dispatch"
	settingsmodule "codedock/backend/internal/settings"
	"codedock/backend/internal/ssh"
	cron "codedock/backend/jobs"
)

// Deps supplies managers, services, and repositories needed to wire background listeners and hooks.
type Deps struct {
	SettingsRepo        settingsmodule.Repository
	CronManager         *cron.CronManager
	DeploymentListeners *notifications.DeploymentListeners
	SSHManager          *ssh.SSHManager
	DispatcherService   *notifications.DispatcherService
	BackupManager       *backup.BackupManager
	BackupService       *backupmodule.Service
	DeploymentService   *deploy.DeploymentService
	Autoscaler          *deploy.AutoscalerWorker
	TrafficRepo         modmonitoring.TrafficRepository
	AnalyticsService    *modmonitoring.Service
	AccessLogPath       string
}

// Configure registers cron schedules, alert hooks, pre-deployment hooks, autoscaling, and log collection.
func Configure(d Deps) {
	if d.SettingsRepo != nil && d.CronManager != nil {
		serverSettings, _ := d.SettingsRepo.GetServerSettings(context.Background())
		if serverSettings != nil && serverSettings.DockerCleanupCron != "" {
			_ = d.CronManager.ScheduleDockerCleanup(serverSettings.DockerCleanupCron)
		}
		if serverSettings != nil && serverSettings.DiskUsageCron != "" {
			_ = d.CronManager.ScheduleDiskUsageCheck(serverSettings.DiskUsageCron, serverSettings.DiskUsageThreshold)
		}
	}

	if d.DeploymentListeners != nil {
		d.DeploymentListeners.Register()
	}

	if d.SSHManager != nil && d.DispatcherService != nil {
		d.SSHManager.OnServerUnreachable = func(server *ssh.Server, err error) {
			baseURL := strings.TrimRight(config.Get().Server.DashboardURL, "/")
			if baseURL == "" {
				baseURL = "http://localhost:8080"
			}
			d.DispatcherService.Dispatch(&notifications.NotificationEvent{
				EventType: notifications.EventServerUnreachable,
				Title:     "Server unreachable: " + server.Name,
				Message:   fmt.Sprintf("Cannot reach Docker daemon on server %s (%s): %v", server.Name, server.IPAddress, err),
				Level:     "error",
				URL:       fmt.Sprintf("%s/servers/%s", baseURL, server.ID),
			})
		}
	}

	if d.BackupManager != nil && d.DispatcherService != nil {
		d.BackupManager.OnBackupFailed = func(recordID, errStr string) {
			baseURL := strings.TrimRight(config.Get().Server.DashboardURL, "/")
			if baseURL == "" {
				baseURL = "http://localhost:8080"
			}
			d.DispatcherService.Dispatch(&notifications.NotificationEvent{
				EventType: notifications.EventBackupFailed,
				Title:     "Backup failed: " + recordID,
				Message:   fmt.Sprintf("Backup execution failed: %s", errStr),
				Level:     "error",
				URL:       fmt.Sprintf("%s/backups", baseURL),
			})
		}
	}

	if d.DeploymentService != nil && d.BackupService != nil {
		d.DeploymentService.BeforeProjectDeployment = func(ctx context.Context, projectID string) error {
			return d.BackupService.BeforeProjectDeployment(ctx, projectID, "")
		}
		d.DeploymentService.BeforeDeployment = d.BackupService.BeforeDeployment
	}

	if d.Autoscaler != nil {
		d.Autoscaler.Start()
	}

	if d.AccessLogPath != "" && d.TrafficRepo != nil && d.AnalyticsService != nil {
		geoResolver, _ := observability.NewGeoIPResolver(os.Getenv("GEOIP_DB_PATH"))
		collector := observability.NewCollector(d.AccessLogPath, &adapters.TrafficCollectorAdapter{Repo: d.TrafficRepo}, d.AnalyticsService.AttributeDomain, geoResolver)
		go collector.Run(context.Background())
	}
}
