package main

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	pkgclient "codedock/cli/client"
	"github.com/spf13/cobra"
)

var secretsCmd = &cobra.Command{
	Use:   "secrets",
	Short: "Manage application secrets",
}

var secretsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List secrets for a project",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetString("project")
		if projectID == "" {
			return fmt.Errorf("--project flag is required")
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		secrets, err := c.GetSecrets(projectID)
		if err != nil {
			return fmt.Errorf("error listing secrets: %w", err)
		}

		if flagJSON {
			return outputJSON(secrets)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "KEY\tVALUE")
		for k, v := range secrets {
			fmt.Fprintf(w, "%s\t%s\n", k, v)
		}
		return w.Flush()
	},
}

var secretsSetCmd = &cobra.Command{
	Use:   "set [KEY=VALUE...]",
	Short: "Set secrets for a project",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID, _ := cmd.Flags().GetString("project")
		if projectID == "" {
			return fmt.Errorf("--project flag is required")
		}

		req := make(pkgclient.SetEnvVarsRequest)
		for _, arg := range args {
			parts := strings.SplitN(arg, "=", 2)
			if len(parts) != 2 {
				return fmt.Errorf("invalid format for secret %q: expected KEY=VALUE", arg)
			}
			req[parts[0]] = parts[1]
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		if err := c.SetSecrets(projectID, req); err != nil {
			return fmt.Errorf("error setting secrets: %w", err)
		}

		if flagJSON {
			return outputJSON(map[string]any{"projectId": projectID, "updated": len(req)})
		}

		fmt.Println("Secrets set successfully")
		return nil
	},
}

func init() {
	secretsListCmd.Flags().StringP("project", "p", "", "Project ID (required)")
	secretsSetCmd.Flags().StringP("project", "p", "", "Project ID (required)")

	secretsCmd.AddCommand(secretsListCmd, secretsSetCmd)
	appsCmd.AddCommand(secretsCmd)
}
