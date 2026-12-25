package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"codedock/cli/config"
	"github.com/spf13/cobra"
)

type profileSummary struct {
	Name          string `json:"name"`
	ServerURL     string `json:"serverUrl"`
	Email         string `json:"email,omitempty"`
	Active        bool   `json:"active"`
	Authenticated bool   `json:"authenticated"`
}

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication profiles",
}

var authListCmd = &cobra.Command{
	Use:   "list",
	Short: "List configured authentication profiles",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		active := cfg.ActiveProfileName()
		names := cfg.ProfileNames()
		items := make([]profileSummary, 0, len(names))
		for _, name := range names {
			p, _ := cfg.GetProfile(name)
			items = append(items, profileSummary{
				Name:          name,
				ServerURL:     p.ServerURL,
				Email:         p.Email,
				Active:        name == active,
				Authenticated: p.ServerURL != "" && p.Token != "",
			})
		}

		if flagJSON {
			return outputJSON(items)
		}

		if len(items) == 0 {
			fmt.Println("No profiles configured. Run 'codedock login' to authenticate.")
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ACTIVE\tNAME\tSERVER\tEMAIL")
		for _, item := range items {
			mark := ""
			if item.Active {
				mark = "*"
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", mark, item.Name, item.ServerURL, item.Email)
		}
		return w.Flush()
	},
}

var authCurrentCmd = &cobra.Command{
	Use:   "current",
	Short: "Show the active authentication profile",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		name := firstNonEmpty(flagProfile, os.Getenv("CODEDOCK_PROFILE"), cfg.ActiveProfileName())
		p, ok := cfg.GetProfile(name)
		summary := profileSummary{
			Name:          name,
			ServerURL:     p.ServerURL,
			Email:         p.Email,
			Active:        name == cfg.ActiveProfileName(),
			Authenticated: ok && p.ServerURL != "" && p.Token != "",
		}

		if flagJSON {
			return outputJSON(summary)
		}

		fmt.Printf("Profile:       %s\n", summary.Name)
		if summary.ServerURL != "" {
			fmt.Printf("Server:        %s\n", summary.ServerURL)
		}
		if summary.Email != "" {
			fmt.Printf("Email:         %s\n", summary.Email)
		}
		fmt.Printf("Authenticated: %t\n", summary.Authenticated)
		return nil
	},
}

var authUseCmd = &cobra.Command{
	Use:   "use <name>",
	Short: "Switch the active authentication profile",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if err := cfg.UseProfile(args[0]); err != nil {
			return err
		}
		if err := config.Save(cfg); err != nil {
			return err
		}
		if flagJSON {
			return outputJSON(map[string]string{"currentProfile": cfg.ActiveProfileName()})
		}
		fmt.Printf("Switched active profile to %s\n", cfg.ActiveProfileName())
		return nil
	},
}

var authDeleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete a saved authentication profile",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if err := cfg.DeleteProfile(args[0]); err != nil {
			return err
		}
		if err := config.Save(cfg); err != nil {
			return err
		}
		if flagJSON {
			return outputJSON(map[string]string{
				"deleted":        args[0],
				"currentProfile": cfg.ActiveProfileName(),
			})
		}
		fmt.Printf("Deleted profile %s\n", args[0])
		return nil
	},
}

func init() {
	authCmd.AddCommand(authListCmd, authCurrentCmd, authUseCmd, authDeleteCmd)
	rootCmd.AddCommand(authCmd)
}
