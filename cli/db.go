package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	pkgclient "codedock/cli/client"
	"github.com/spf13/cobra"
)

var dbCmd = &cobra.Command{
	Use:     "db",
	Aliases: []string{"database"},
	Short:   "Manage databases",
}

var dbListCmd = &cobra.Command{
	Use:   "list",
	Short: "List databases",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetString("project")

		c, err := getClient()
		if err != nil {
			return err
		}
		dbs, err := c.ListDatabases(projectID)
		if err != nil {
			return fmt.Errorf("error listing databases: %w", err)
		}

		if flagJSON {
			return outputJSON(dbs)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tENGINE\tSTATUS")
		for _, db := range dbs {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", db.ID, db.Name, db.Engine, db.Status)
		}
		return w.Flush()
	},
}

var dbCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a database",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetString("project")
		envID, _ := cmd.Flags().GetString("environment")
		name, _ := cmd.Flags().GetString("name")
		engine, _ := cmd.Flags().GetString("engine")

		if projectID == "" || envID == "" || name == "" || engine == "" {
			return fmt.Errorf("--project, --environment, --name, and --engine flags are required")
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		req := &pkgclient.CreateDatabaseRequest{
			ProjectID:     projectID,
			EnvironmentID: envID,
			Name:          name,
			Engine:        pkgclient.DatabaseEngine(engine),
		}

		created, err := c.CreateDatabase(req)
		if err != nil {
			return fmt.Errorf("error creating database: %w", err)
		}

		if flagJSON {
			return outputJSON(created)
		}

		fmt.Printf("Database %s created successfully with ID: %s\n", created.Name, created.ID)
		return nil
	},
}

var dbDestroyCmd = &cobra.Command{
	Use:     "destroy [id]",
	Aliases: []string{"delete"},
	Short:   "Destroy a database",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		if err := c.DeleteDatabase(args[0]); err != nil {
			return fmt.Errorf("error destroying database: %w", err)
		}

		if flagJSON {
			return outputJSON(map[string]any{"id": args[0], "deleted": true})
		}

		fmt.Printf("Database %s destroyed successfully\n", args[0])
		return nil
	},
}

var dbImportCmd = &cobra.Command{
	Use:   "import [id]",
	Short: "Import database data from a remote URL",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		sourceURL, _ := cmd.Flags().GetString("source")
		if sourceURL == "" {
			return fmt.Errorf("--source flag is required")
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		req := &pkgclient.ImportDatabaseRequest{SourceURL: sourceURL}
		if err := c.ImportDatabase(args[0], req); err != nil {
			return fmt.Errorf("error importing database data: %w", err)
		}

		if flagJSON {
			return outputJSON(map[string]any{"id": args[0], "status": "initiated"})
		}

		fmt.Printf("Data import initiated for database %s\n", args[0])
		return nil
	},
}

func init() {
	dbListCmd.Flags().StringP("project", "p", "", "Project ID (optional)")

	dbCreateCmd.Flags().StringP("project", "p", "", "Project ID (required)")
	dbCreateCmd.Flags().StringP("environment", "e", "", "Environment ID (required)")
	dbCreateCmd.Flags().StringP("name", "n", "", "Database name (required)")
	dbCreateCmd.Flags().String("engine", "postgres", "Database engine (e.g. postgres, mysql)")

	dbImportCmd.Flags().StringP("source", "s", "", "Source public connection URL (required)")

	dbCmd.AddCommand(dbListCmd, dbCreateCmd, dbDestroyCmd, dbImportCmd)
	rootCmd.AddCommand(dbCmd)
}
