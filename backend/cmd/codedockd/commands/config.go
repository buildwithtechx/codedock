package commands

import (
	"context"
	"fmt"
	"os"
	"strings"

	"codedock/backend/internal/config"
	"codedock/backend/internal/notifications"
	"codedock/backend/internal/settings"
)

func runConfig() {
	_, db, vault := InitDataDir()
	defer db.Close()
	repo := settings.NewSettingsRepo(db, vault)
	notifRepo := notifications.NewNotificationSettingsRepo(db)
	settings, err := repo.GetServerSettings(context.Background())
	if err != nil {
		exitError("Failed to load settings: %v", err)
	}

	if len(os.Args) < 3 {
		fmt.Println("Current configuration:")
		fmt.Printf("  site-name:         %s\n", settings.SiteName)
		fmt.Printf("  registration:      %v\n", settings.RegistrationEnabled)
		fmt.Printf("  telemetry:         %v\n", settings.TelemetryEnabled)
		fmt.Printf("  domain:            %s\n", config.Get().Server.Domain)
		notif, err := notifRepo.GetNotificationSettings(context.Background())
		if err != nil {
			fmt.Printf("  smtp-enabled:      (unavailable: %v)\n", err)
			fmt.Printf("  resend-enabled:    (unavailable: %v)\n", err)
		} else if notif != nil {
			fmt.Printf("  smtp-enabled:      %v\n", notif.SMTPEnabled)
			fmt.Printf("  resend-enabled:    %v\n", notif.ResendEnabled)
		}
		fmt.Println("\nUsage: codedockd config <key>=<value>")
		fmt.Println("  e.g.  codedockd config site-name=MyCodedock")
		fmt.Println("        codedockd config registration=true")
		fmt.Println("  Note: panel-domain and wildcard-domain are set via .env, not here.")
		return
	}

	key, value, ok := strings.Cut(os.Args[2], "=")
	if !ok {
		exitError("Usage: codedockd config <key>=<value>")
	}

	switch key {
	case "site-name":
		settings.SiteName = value
	case "registration":
		enabled, err := parseConfigBool(key, value)
		if err != nil {
			exitError("%v", err)
		}
		settings.RegistrationEnabled = enabled
	case "telemetry":
		enabled, err := parseConfigBool(key, value)
		if err != nil {
			exitError("%v", err)
		}
		settings.TelemetryEnabled = enabled
	default:
		exitError("Unknown config key: %s (try: site-name, registration, telemetry)", key)
	}

	if err := repo.UpdateServerSettings(context.Background(), settings); err != nil {
		exitError("Failed to update settings: %v", err)
	}
	fmt.Printf("✅ %s set to %s\n", key, value)
}

func parseConfigBool(key, value string) (bool, error) {
	switch value {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("invalid value %q for %s (expected true or false)", value, key)
	}
}
