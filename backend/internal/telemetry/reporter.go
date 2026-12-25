package telemetry

import (
	"context"
	"database/sql"
	"log/slog"
	"runtime"
	"time"

	"codedock/backend/internal/config"
	"codedock/backend/internal/store"
)

func StartTelemetryReporter(db *sql.DB, version string) {
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()

		time.Sleep(5 * time.Minute)
		pingTelemetry(db, version)

		for range ticker.C {
			pingTelemetry(db, version)
		}
	}()
}

func pingTelemetry(db *sql.DB, version string) {
	queries := store.New(db)
	settings, err := queries.GetTelemetrySettings(context.Background())
	if err != nil || !settings.TelemetryEnabled {
		return
	}

	activeApps, _ := queries.CountTelemetryServices(context.Background())

	slog.Info("telemetry", "instance", settings.ID, "version", version, "os", runtime.GOOS, "arch", runtime.GOARCH, "apps", activeApps)

	Track(settings.ID, "telemetry_heartbeat", map[string]any{
		"version":     version,
		"os":          runtime.GOOS,
		"arch":        runtime.GOARCH,
		"active_apps": int(activeApps),
		"cloud_mode":  config.Get().Cloud.Enabled,
	})
}
