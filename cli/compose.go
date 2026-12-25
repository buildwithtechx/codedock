package main

import (
	"fmt"
	"os"

	codedockclient "codedock/cli/client"
	"github.com/spf13/cobra"
)

var composeCmd = &cobra.Command{
	Use:   "compose",
	Short: "Manage docker-compose deployments",
}

var composeAnalyzeCmd = &cobra.Command{
	Use:   "analyze <file>",
	Short: "Analyze a docker-compose.yml file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filename := args[0]
		content, err := os.ReadFile(filename)
		if err != nil {
			return fmt.Errorf("failed to read file: %w", err)
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		projectID, _ := cmd.Flags().GetString("project")

		req := &codedockclient.ComposeAnalyzeRequest{
			ProjectID:      projectID,
			ComposeContent: string(content),
		}

		if !flagJSON {
			fmt.Println("Analyzing compose file...")
		}
		res, err := c.AnalyzeCompose(req)
		if err != nil {
			return fmt.Errorf("failed to analyze compose: %w", err)
		}

		if flagJSON {
			return outputJSON(res)
		}

		fmt.Println("Analysis complete!")
		fmt.Printf("Found %d app services and %d databases.\n", len(res.AppServices), len(res.Databases))
		return nil
	},
}

var composeDeployCmd = &cobra.Command{
	Use:   "deploy <file>",
	Short: "Deploy a docker-compose.yml file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filename := args[0]
		content, err := os.ReadFile(filename)
		if err != nil {
			return fmt.Errorf("failed to read file: %w", err)
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		projectID, _ := cmd.Flags().GetString("project")

		if !flagJSON {
			fmt.Printf("Deploying compose file %s...\n", filename)
		}
		count, err := c.DeployCompose(projectID, content, filename)
		if err != nil {
			return fmt.Errorf("failed to deploy compose: %w", err)
		}

		if flagJSON {
			return outputJSON(map[string]int{"created": count})
		}

		fmt.Printf("Deployment successful! Created %d resources.\n", count)
		return nil
	},
}

func init() {
	composeAnalyzeCmd.Flags().StringP("project", "p", "", "Project ID (optional)")
	composeDeployCmd.Flags().StringP("project", "p", "", "Project ID (optional)")

	composeCmd.AddCommand(composeAnalyzeCmd)
	composeCmd.AddCommand(composeDeployCmd)
	rootCmd.AddCommand(composeCmd)
}
