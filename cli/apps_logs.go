package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var logsCmd = &cobra.Command{
	Use:   "logs [deployment_id]",
	Short: "View logs for a deployment",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		logs, err := c.GetDeploymentLogs(args[0])
		if err != nil {
			return fmt.Errorf("error fetching logs: %w", err)
		}

		if flagJSON {
			return outputJSON(map[string]string{"deploymentId": args[0], "logs": logs})
		}

		fmt.Println(logs)
		return nil
	},
}

func init() {
	appsCmd.AddCommand(logsCmd)
}
