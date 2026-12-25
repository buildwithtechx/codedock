package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var aiModeFlag string

var aiCmd = &cobra.Command{
	Use:   "ai [prompt...]",
	Short: "Ask the instance-aware Codedock AI Copilot to inspect resources or propose actions",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runAIAsk(strings.Join(args, " "))
	},
}

var aiAskCmd = &cobra.Command{
	Use:   "ask [prompt...]",
	Short: "Send a prompt to the Codedock AI Copilot",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runAIAsk(strings.Join(args, " "))
	},
}

var aiConfirmCmd = &cobra.Command{
	Use:   "confirm <action-id>",
	Short: "Approve and execute a pending AI action by ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		res, err := c.ConfirmAIAction(args[0])
		if err != nil {
			return fmt.Errorf("error confirming action: %w", err)
		}
		if flagJSON {
			return outputJSON(res)
		}
		fmt.Printf("Action %s executed successfully.\n", args[0])
		if tool, ok := res["tool"].(string); ok && tool != "" {
			fmt.Printf("Tool: %s\n", tool)
		}
		return nil
	},
}

func runAIAsk(prompt string) error {
	c, err := getClient()
	if err != nil {
		return err
	}
	resp, err := c.AskAI(prompt, aiModeFlag)
	if err != nil {
		return fmt.Errorf("error querying Codedock AI: %w", err)
	}

	if flagJSON {
		return outputJSON(resp)
	}

	if len(resp.Steps) > 0 {
		fmt.Println("Executed MCP Steps:")
		for _, s := range resp.Steps {
			fmt.Printf("  • [%s] %s — %s\n", s.Status, s.Tool, s.Label)
		}
		fmt.Println()
	}

	fmt.Println(resp.Reply)

	if len(resp.PendingActions) > 0 {
		fmt.Println("\nPending Actions (Require Approval):")
		for _, a := range resp.PendingActions {
			fmt.Printf("  • %s — %s (%s %s)\n", a.ActionID, a.Title, a.Method, a.Path)
			fmt.Printf("    Run: codedock ai confirm %s\n", a.ActionID)
		}
	}
	return nil
}

func init() {
	aiCmd.PersistentFlags().StringVar(&aiModeFlag, "mode", "agent", "Assistant mode: 'agent' or 'plan'")
	aiCmd.AddCommand(aiAskCmd)
	aiCmd.AddCommand(aiConfirmCmd)
	rootCmd.AddCommand(aiCmd)
}
