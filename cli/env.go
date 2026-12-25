package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	pkgclient "codedock/cli/client"
	"github.com/spf13/cobra"
)

var envCmd = &cobra.Command{
	Use:     "environments",
	Aliases: []string{"environment", "env"},
	Short:   "Manage environments",
}

var envListCmd = &cobra.Command{
	Use:   "list",
	Short: "List environments for a project",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetString("project")
		if projectID == "" {
			return fmt.Errorf("--project flag is required")
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		envs, err := c.ListEnvironments(projectID)
		if err != nil {
			return fmt.Errorf("error listing environments: %w", err)
		}

		if flagJSON {
			return outputJSON(envs)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ID\tPROJECT_ID\tNAME\tDEFAULT")
		for _, e := range envs {
			fmt.Fprintf(w, "%s\t%s\t%s\t%v\n", e.ID, e.ProjectID, e.Name, e.IsDefault)
		}
		return w.Flush()
	},
}

var envCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an environment",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetString("project")
		name, _ := cmd.Flags().GetString("name")
		isDefault, _ := cmd.Flags().GetBool("default")

		if projectID == "" || name == "" {
			return fmt.Errorf("--project and --name flags are required")
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		req := &pkgclient.EnvironmentConfig{
			Name:      name,
			IsDefault: isDefault,
		}

		created, err := c.CreateEnvironment(projectID, req)
		if err != nil {
			return fmt.Errorf("error creating environment: %w", err)
		}

		if flagJSON {
			return outputJSON(created)
		}

		fmt.Printf("Environment %s created successfully with ID: %s\n", created.Name, created.ID)
		return nil
	},
}

var envDestroyCmd = &cobra.Command{
	Use:     "destroy [id]",
	Aliases: []string{"delete"},
	Short:   "Destroy an environment",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		if err := c.DeleteEnvironment(args[0]); err != nil {
			return fmt.Errorf("error destroying environment: %w", err)
		}

		if flagJSON {
			return outputJSON(map[string]any{"id": args[0], "deleted": true})
		}

		fmt.Printf("Environment %s destroyed successfully\n", args[0])
		return nil
	},
}

func init() {
	envListCmd.Flags().StringP("project", "p", "", "Project ID (required)")

	envCreateCmd.Flags().StringP("project", "p", "", "Project ID (required)")
	envCreateCmd.Flags().StringP("name", "n", "", "Environment name (required)")
	envCreateCmd.Flags().Bool("default", false, "Set as default environment")

	envCmd.AddCommand(envListCmd, envCreateCmd, envDestroyCmd)
	rootCmd.AddCommand(envCmd)
}
