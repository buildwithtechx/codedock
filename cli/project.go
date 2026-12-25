package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	pkgclient "codedock/cli/client"
	"github.com/spf13/cobra"
)

var projectCmd = &cobra.Command{
	Use:     "projects",
	Aliases: []string{"project"},
	Short:   "Manage projects",
}

var projectListCmd = &cobra.Command{
	Use:   "list",
	Short: "List projects",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		projects, err := c.ListProjects()
		if err != nil {
			return fmt.Errorf("error listing projects: %w", err)
		}

		if flagJSON {
			return outputJSON(projects)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tDESCRIPTION")
		for _, p := range projects {
			fmt.Fprintf(w, "%s\t%s\t%s\n", p.ID, p.Name, p.Description)
		}
		return w.Flush()
	},
}

var projectGetCmd = &cobra.Command{
	Use:   "get [id]",
	Short: "Get details for a project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		project, err := c.GetProject(args[0])
		if err != nil {
			return fmt.Errorf("error getting project: %w", err)
		}

		if flagJSON {
			return outputJSON(project)
		}

		fmt.Printf("ID:          %s\n", project.ID)
		fmt.Printf("Name:        %s\n", project.Name)
		if project.Description != "" {
			fmt.Printf("Description: %s\n", project.Description)
		}
		return nil
	},
}

var projectCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a project",
	RunE: func(cmd *cobra.Command, args []string) error {
		name, _ := cmd.Flags().GetString("name")
		desc, _ := cmd.Flags().GetString("description")

		if name == "" {
			return fmt.Errorf("--name flag is required")
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		req := &pkgclient.CreateProjectRequest{
			Name:        name,
			Description: desc,
		}

		created, err := c.CreateProject(req)
		if err != nil {
			return fmt.Errorf("error creating project: %w", err)
		}

		if flagJSON {
			return outputJSON(created)
		}

		fmt.Printf("Project %s created successfully with ID: %s\n", created.Name, created.ID)
		return nil
	},
}

var projectDestroyCmd = &cobra.Command{
	Use:     "destroy [id]",
	Aliases: []string{"delete"},
	Short:   "Destroy a project",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		if err := c.DeleteProject(args[0]); err != nil {
			return fmt.Errorf("error destroying project: %w", err)
		}

		if flagJSON {
			return outputJSON(map[string]any{"id": args[0], "deleted": true})
		}

		fmt.Printf("Project %s destroyed successfully\n", args[0])
		return nil
	},
}

func init() {
	projectCreateCmd.Flags().StringP("name", "n", "", "Project name (required)")
	projectCreateCmd.Flags().StringP("description", "d", "", "Project description")

	projectCmd.AddCommand(projectListCmd, projectGetCmd, projectCreateCmd, projectDestroyCmd)
	rootCmd.AddCommand(projectCmd)
}
