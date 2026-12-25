package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	pkgclient "codedock/cli/client"
	"github.com/spf13/cobra"
)

var backupCmd = &cobra.Command{
	Use:     "backups",
	Aliases: []string{"backup"},
	Short:   "Manage database backups",
}

var backupListCmd = &cobra.Command{
	Use:   "list",
	Short: "List database backups",
	RunE: func(cmd *cobra.Command, args []string) error {
		databaseID, _ := cmd.Flags().GetString("database")

		c, err := getClient()
		if err != nil {
			return err
		}
		backups, err := c.ListBackups(databaseID)
		if err != nil {
			return fmt.Errorf("error listing backups: %w", err)
		}

		if flagJSON {
			return outputJSON(backups)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tSCHEDULE\tSTATUS")
		for _, b := range backups {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", b.ID, b.Name, b.Schedule, b.Status)
		}
		return w.Flush()
	},
}

var backupCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a database backup",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetString("project")
		databaseID, _ := cmd.Flags().GetString("database")
		name, _ := cmd.Flags().GetString("name")
		schedule, _ := cmd.Flags().GetString("schedule")

		if projectID == "" || databaseID == "" || name == "" || schedule == "" {
			return fmt.Errorf("--project, --database, --name, and --schedule flags are required")
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		req := &pkgclient.BackupConfig{
			DatabaseID: databaseID,
			Name:       name,
			Schedule:   schedule,
		}

		created, err := c.CreateBackup(req)
		if err != nil {
			return fmt.Errorf("error creating backup: %w", err)
		}

		if flagJSON {
			return outputJSON(created)
		}

		fmt.Printf("Backup %s created successfully with ID: %s\n", created.Name, created.ID)
		return nil
	},
}

var backupTriggerCmd = &cobra.Command{
	Use:   "trigger [id]",
	Short: "Trigger a database backup manually",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		record, err := c.TriggerBackup(args[0])
		if err != nil {
			return fmt.Errorf("error triggering backup: %w", err)
		}

		if flagJSON {
			return outputJSON(record)
		}

		fmt.Printf("Backup triggered successfully with record ID: %s\n", record.ID)
		return nil
	},
}

var backupHistoryCmd = &cobra.Command{
	Use:   "history [id]",
	Short: "List backup records for a backup config",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		records, err := c.ListBackupRecords(args[0])
		if err != nil {
			return fmt.Errorf("error fetching backup history: %w", err)
		}

		if flagJSON {
			return outputJSON(records)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ID\tSTATUS\tSTARTED\tCOMPLETED\tSIZE")
		for _, r := range records {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\n", r.ID, r.Status, r.StartedAt, r.CompletedAt, r.FileSizeBytes)
		}
		return w.Flush()
	},
}

func init() {
	backupListCmd.Flags().StringP("database", "d", "", "Database ID (optional)")

	backupCreateCmd.Flags().StringP("project", "p", "", "Project ID (required)")
	backupCreateCmd.Flags().StringP("database", "d", "", "Database ID (required)")
	backupCreateCmd.Flags().StringP("name", "n", "", "Backup name (required)")
	backupCreateCmd.Flags().StringP("schedule", "s", "", "Backup schedule cron (required)")

	backupCmd.AddCommand(backupListCmd, backupCreateCmd, backupTriggerCmd, backupHistoryCmd)
	dbCmd.AddCommand(backupCmd)
}
