package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var meCmd = &cobra.Command{
	Use:     "me",
	Aliases: []string{"whoami"},
	Short:   "Show current logged-in user",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}

		user, err := c.Me()
		if err != nil {
			return fmt.Errorf("failed to fetch user profile: %w", err)
		}

		if flagJSON {
			return outputJSON(user)
		}

		fmt.Println("Logged in as:")
		fmt.Printf("  Name:  %s\n", user.Name)
		fmt.Printf("  Email: %s\n", user.Email)
		fmt.Printf("  Role:  %s\n", user.Role)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(meCmd)
}
