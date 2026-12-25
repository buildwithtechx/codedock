package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	pkgclient "codedock/cli/client"
	"github.com/spf13/cobra"
)

var appsCmd = &cobra.Command{
	Use:   "apps",
	Short: "Manage applications",
}

var appsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List applications",
	RunE: func(cmd *cobra.Command, args []string) error {
		envID, _ := cmd.Flags().GetString("environment")
		if envID == "" {
			return fmt.Errorf("--environment flag is required")
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		apps, err := c.ListServices(envID)
		if err != nil {
			return fmt.Errorf("error listing applications: %w", err)
		}

		if flagJSON {
			return outputJSON(apps)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tSTATUS\tDOMAIN")
		for _, app := range apps {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", app.ID, app.Name, app.Status, app.Domain)
		}
		return w.Flush()
	},
}

var appsGetCmd = &cobra.Command{
	Use:   "get [id]",
	Short: "Get details for an application",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		app, err := c.GetService(args[0])
		if err != nil {
			return fmt.Errorf("error getting application: %w", err)
		}

		if flagJSON {
			return outputJSON(app)
		}

		fmt.Printf("ID:          %s\n", app.ID)
		fmt.Printf("Name:        %s\n", app.Name)
		fmt.Printf("Status:      %s\n", app.Status)
		if app.Domain != "" {
			fmt.Printf("Domain:      %s\n", app.Domain)
		}
		if app.RepositoryURL != "" {
			fmt.Printf("Repository:  %s (branch: %s)\n", app.RepositoryURL, app.Branch)
		}
		fmt.Printf("Project ID:  %s\n", app.ProjectID)
		fmt.Printf("Environment: %s\n", app.EnvironmentID)
		return nil
	},
}

var appsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an application",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetString("project")
		envID, _ := cmd.Flags().GetString("environment")
		name, _ := cmd.Flags().GetString("name")
		repoURL, _ := cmd.Flags().GetString("repo")
		branch, _ := cmd.Flags().GetString("branch")

		if projectID == "" || envID == "" || name == "" {
			return fmt.Errorf("--project, --environment, and --name flags are required")
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		app := &pkgclient.AppService{
			ProjectID:     projectID,
			EnvironmentID: envID,
			Name:          name,
			RepositoryURL: repoURL,
			Branch:        branch,
		}

		created, err := c.CreateService(app)
		if err != nil {
			return fmt.Errorf("error creating application: %w", err)
		}

		if flagJSON {
			return outputJSON(created)
		}

		fmt.Printf("Application %s created successfully with ID: %s\n", created.Name, created.ID)
		return nil
	},
}

var appsDestroyCmd = &cobra.Command{
	Use:     "destroy [id]",
	Aliases: []string{"delete"},
	Short:   "Destroy an application",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		if err := c.DeleteService(args[0]); err != nil {
			return fmt.Errorf("error destroying application: %w", err)
		}

		if flagJSON {
			return outputJSON(map[string]any{"id": args[0], "deleted": true})
		}

		fmt.Printf("Application %s destroyed successfully\n", args[0])
		return nil
	},
}

func init() {
	appsListCmd.Flags().StringP("environment", "e", "", "Environment ID (required)")

	appsCreateCmd.Flags().StringP("project", "p", "", "Project ID (required)")
	appsCreateCmd.Flags().StringP("environment", "e", "", "Environment ID (required)")
	appsCreateCmd.Flags().StringP("name", "n", "", "Application name (required)")
	appsCreateCmd.Flags().String("repo", "", "Repository URL")
	appsCreateCmd.Flags().String("branch", "main", "Branch name")

	appsCmd.AddCommand(appsListCmd, appsGetCmd, appsCreateCmd, appsDestroyCmd)
	rootCmd.AddCommand(appsCmd)
}
