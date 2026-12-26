package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	pkgclient "codedock/cli/client"
	"github.com/spf13/cobra"
)

var projectRoutingCmd = &cobra.Command{
	Use:   "routing",
	Short: "Manage project routing and edge protection",
}

var routeProtectionCmd = &cobra.Command{
	Use:   "protection",
	Short: "Manage edge password protection for project routes",
}

var routeProtectionListCmd = &cobra.Command{
	Use:   "list <project-id>",
	Short: "List route protection statuses for a project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		statuses, err := c.ListRouteProtection(args[0])
		if err != nil {
			return fmt.Errorf("error listing route protection: %w", err)
		}

		if flagJSON {
			return outputJSON(statuses)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "HOSTNAME\tENABLED\tSTATUS")
		for _, s := range statuses {
			fmt.Fprintf(w, "%s\t%t\t%s\n", s.Hostname, s.Enabled, s.Status)
		}
		return w.Flush()
	},
}

var routeProtectionProtectCmd = &cobra.Command{
	Use:   "protect <project-id> <hostname>",
	Short: "Protect a route with a password challenge",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID := args[0]
		hostname := args[1]
		pwdFile, _ := cmd.Flags().GetString("password-file")
		pwd, _ := cmd.Flags().GetString("password")

		password := pwd
		if pwdFile != "" {
			if pwdFile == "-" {
				reader := bufio.NewReader(os.Stdin)
				line, err := reader.ReadString('\n')
				if err != nil && err != io.EOF {
					return fmt.Errorf("error reading password from stdin: %w", err)
				}
				password = strings.TrimRight(line, "\r\n")
			} else {
				content, err := os.ReadFile(pwdFile)
				if err != nil {
					return fmt.Errorf("error reading password file: %w", err)
				}
				password = strings.TrimRight(string(content), "\r\n")
			}
		}

		if len(password) < 12 {
			return fmt.Errorf("password must be at least 12 characters long")
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		res, err := c.ChangeRouteProtection(projectID, &pkgclient.RouteProtectionInput{
			Hostname: hostname,
			Action:   "protect",
			Password: password,
		})
		if err != nil {
			return fmt.Errorf("error protecting route: %w", err)
		}

		if flagJSON {
			return outputJSON(res)
		}

		fmt.Printf("Route %s protected successfully (status: %s)\n", res.Hostname, res.Status)
		return nil
	},
}

var routeProtectionUnlockCmd = &cobra.Command{
	Use:   "unlock <project-id> <hostname>",
	Short: "Remove password protection from a route",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID := args[0]
		hostname := args[1]
		yes, _ := cmd.Flags().GetBool("yes")

		if !yes {
			if flagJSON {
				return fmt.Errorf("unlock requires --yes when using --json")
			}
			fmt.Fprintf(os.Stderr, "Make %s public without password challenge? (y/N): ", hostname)
			var resp string
			fmt.Scanln(&resp)
			if strings.ToLower(strings.TrimSpace(resp)) != "y" {
				fmt.Fprintln(os.Stderr, "Cancelled")
				return nil
			}
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		res, err := c.ChangeRouteProtection(projectID, &pkgclient.RouteProtectionInput{
			Hostname: hostname,
			Action:   "unlock",
		})
		if err != nil {
			return fmt.Errorf("error unlocking route: %w", err)
		}

		if flagJSON {
			return outputJSON(res)
		}

		fmt.Printf("Route %s is now public (status: %s)\n", res.Hostname, res.Status)
		return nil
	},
}

var routeProtectionRevokeCmd = &cobra.Command{
	Use:   "revoke <project-id> <hostname>",
	Short: "Revoke all active browser sessions for a route",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID := args[0]
		hostname := args[1]

		c, err := getClient()
		if err != nil {
			return err
		}
		res, err := c.ChangeRouteProtection(projectID, &pkgclient.RouteProtectionInput{
			Hostname: hostname,
			Action:   "revoke",
		})
		if err != nil {
			return fmt.Errorf("error revoking sessions: %w", err)
		}

		if flagJSON {
			return outputJSON(res)
		}

		fmt.Printf("Sessions revoked for route %s (status: %s)\n", res.Hostname, res.Status)
		return nil
	},
}

var routeProtectionRetryCmd = &cobra.Command{
	Use:   "retry <project-id> <hostname>",
	Short: "Retry applying route protection at edge",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectID := args[0]
		hostname := args[1]

		c, err := getClient()
		if err != nil {
			return err
		}
		res, err := c.ChangeRouteProtection(projectID, &pkgclient.RouteProtectionInput{
			Hostname: hostname,
			Action:   "retry",
		})
		if err != nil {
			return fmt.Errorf("error retrying edge protection: %w", err)
		}

		if flagJSON {
			return outputJSON(res)
		}

		fmt.Printf("Edge protection retried for route %s (status: %s)\n", res.Hostname, res.Status)
		return nil
	},
}

func init() {
	routeProtectionProtectCmd.Flags().String("password", "", "Protection password (min 12 chars)")
	routeProtectionProtectCmd.Flags().String("password-file", "", "Password file or '-' for stdin")

	routeProtectionUnlockCmd.Flags().BoolP("yes", "y", false, "Confirm making the route public without prompt")

	routeProtectionCmd.AddCommand(
		routeProtectionListCmd,
		routeProtectionProtectCmd,
		routeProtectionUnlockCmd,
		routeProtectionRevokeCmd,
		routeProtectionRetryCmd,
	)

	projectRoutingCmd.AddCommand(routeProtectionCmd)
	projectCmd.AddCommand(projectRoutingCmd)
}
