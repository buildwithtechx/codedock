package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"codedock/cli/config"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Log out of your Codedock account and clear credentials",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			var syntaxErr *json.SyntaxError
			var typeErr *json.UnmarshalTypeError
			if errors.As(err, &syntaxErr) || errors.As(err, &typeErr) {
				if clearErr := clearConfig(); clearErr != nil {
					return fmt.Errorf("failed to load corrupted config (%w) and failed to clear credentials (%w)", err, clearErr)
				}
				return fmt.Errorf("config was corrupted and local credentials have been cleared: %w", err)
			}
			return fmt.Errorf("failed to load config: %w", err)
		}

		targetProfile := firstNonEmpty(flagProfile, os.Getenv("CODEDOCK_PROFILE"), cfg.ActiveProfileName())
		if c, err := getClient(); err == nil {
			_ = c.Logout()
		}

		if _, ok := cfg.GetProfile(targetProfile); ok {
			if err := cfg.DeleteProfile(targetProfile); err != nil {
				return fmt.Errorf("failed to remove profile %q: %w", targetProfile, err)
			}
			if err := config.Save(cfg); err != nil {
				return fmt.Errorf("failed to save config: %w", err)
			}
		} else if len(cfg.Profiles) == 0 && flagProfile == "" && os.Getenv("CODEDOCK_PROFILE") == "" {
			if err := clearConfig(); err != nil {
				return fmt.Errorf("failed to clear config: %w", err)
			}
		} else {
			return fmt.Errorf("profile %q not found", targetProfile)
		}

		if flagJSON {
			return outputJSON(map[string]any{
				"loggedOut": true,
				"profile":   targetProfile,
			})
		}

		fmt.Printf("Successfully logged out (profile: %s).\n", targetProfile)
		return nil
	},
}

func clearConfig() error {
	return config.Save(&config.Config{})
}

func init() {
	rootCmd.AddCommand(logoutCmd)
}
