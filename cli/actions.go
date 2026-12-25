package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var actionsCmd = &cobra.Command{
	Use:   "actions",
	Short: "Manage CI workflows, execution runs, and runners",
}

var actionsWorkflowsCmd = &cobra.Command{
	Use:   "workflows",
	Short: "List action workflows",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		workflows, err := c.ListWorkflows()
		if err != nil {
			return fmt.Errorf("error listing workflows: %w", err)
		}

		if flagJSON {
			return outputJSON(workflows)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tTRIGGER\tENABLED")
		for _, wf := range workflows {
			fmt.Fprintf(w, "%s\t%s\t%s\t%t\n", wf.ID, wf.Name, wf.Trigger, wf.Enabled)
		}
		return w.Flush()
	},
}

var actionsRunsCmd = &cobra.Command{
	Use:   "runs",
	Short: "List action execution runs",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		runs, err := c.ListRuns()
		if err != nil {
			return fmt.Errorf("error listing action runs: %w", err)
		}

		if flagJSON {
			return outputJSON(runs)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\t#\tSTATUS\tTRIGGERED_BY\tDURATION")
		for _, r := range runs {
			fmt.Fprintf(w, "%s\t%s\t#%d\t%s\t%s\t%ds\n", r.ID, r.Name, r.Number, r.Status, r.TriggeredBy, r.DurationS)
		}
		return w.Flush()
	},
}

var actionsRunRetryCmd = &cobra.Command{
	Use:   "retry <run-id>",
	Short: "Retry an action run",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		c, err := getClient()
		if err != nil {
			return err
		}
		run, err := c.RetryRun(id)
		if err != nil {
			return fmt.Errorf("error retrying action run: %w", err)
		}

		if flagJSON {
			return outputJSON(run)
		}

		fmt.Printf("Action run retried: %s (#%d, Status: %s)\n", run.Name, run.Number, run.Status)
		return nil
	},
}

var actionsRunCancelCmd = &cobra.Command{
	Use:   "cancel <run-id>",
	Short: "Cancel an active action run",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		c, err := getClient()
		if err != nil {
			return err
		}
		run, err := c.CancelRun(id)
		if err != nil {
			return fmt.Errorf("error cancelling action run: %w", err)
		}

		if flagJSON {
			return outputJSON(run)
		}

		fmt.Printf("Action run cancelled: %s (#%d, Status: %s)\n", run.Name, run.Number, run.Status)
		return nil
	},
}

var actionsRunnersCmd = &cobra.Command{
	Use:   "runners",
	Short: "List action execution runners",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		runners, err := c.ListRunners()
		if err != nil {
			return fmt.Errorf("error listing runners: %w", err)
		}

		if flagJSON {
			return outputJSON(runners)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tMODE\tSTATUS\tENABLED")
		for _, r := range runners {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%t\n", r.ID, r.Name, r.Mode, r.Status, r.Enabled)
		}
		return w.Flush()
	},
}

func init() {
	actionsRunsCmd.AddCommand(actionsRunRetryCmd)
	actionsRunsCmd.AddCommand(actionsRunCancelCmd)

	actionsCmd.AddCommand(actionsWorkflowsCmd)
	actionsCmd.AddCommand(actionsRunsCmd)
	actionsCmd.AddCommand(actionsRunnersCmd)

	rootCmd.AddCommand(actionsCmd)
}
