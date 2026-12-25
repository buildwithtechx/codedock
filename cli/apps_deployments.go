package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var deploymentsCmd = &cobra.Command{
	Use:     "deployments",
	Aliases: []string{"deployment"},
	Short:   "Manage app deployments",
}

var deploymentsListCmd = &cobra.Command{
	Use:   "list [service_id]",
	Short: "List deployments for a service",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		deployments, err := c.ListDeployments(args[0])
		if err != nil {
			return fmt.Errorf("error listing deployments: %w", err)
		}

		if flagJSON {
			return outputJSON(deployments)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ID\tSTATUS\tBRANCH\tCOMMIT\tCREATED")
		for _, d := range deployments {
			createdAt := d.CreatedAt.Format("2006-01-02 15:04:05")
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", d.ID, d.Status, d.Branch, d.CommitHash, createdAt)
		}
		return w.Flush()
	},
}

func init() {
	deploymentsCmd.AddCommand(deploymentsListCmd)
	appsCmd.AddCommand(deploymentsCmd)
}
