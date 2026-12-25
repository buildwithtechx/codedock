package main

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	pkgclient "codedock/cli/client"
	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:     "servers",
	Aliases: []string{"server"},
	Short:   "Manage servers",
}

var serverListCmd = &cobra.Command{
	Use:   "list",
	Short: "List servers",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		servers, err := c.ListServers()
		if err != nil {
			return fmt.Errorf("error listing servers: %w", err)
		}

		if flagJSON {
			return outputJSON(servers)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tHOST\tTYPE\tSTATUS")
		for _, s := range servers {
			host := s.IPAddress
			if host == "" {
				host = "127.0.0.1"
			}
			serverType := "Remote SSH"
			if s.IsLocal {
				serverType = "Local Docker"
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", s.ID, s.Name, host, serverType, s.Status)
		}
		return w.Flush()
	},
}

var serverGetCmd = &cobra.Command{
	Use:   "get [id]",
	Short: "Get details for a server",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		s, err := c.GetServer(args[0])
		if err != nil {
			return fmt.Errorf("error getting server: %w", err)
		}

		if flagJSON {
			return outputJSON(s)
		}

		host := s.IPAddress
		if host == "" {
			host = "127.0.0.1"
		}
		serverType := "Remote SSH"
		if s.IsLocal {
			serverType = "Local Docker"
		}
		fmt.Printf("ID:     %s\n", s.ID)
		fmt.Printf("Name:   %s\n", s.Name)
		fmt.Printf("Host:   %s\n", host)
		fmt.Printf("Type:   %s\n", serverType)
		fmt.Printf("Status: %s\n", s.Status)
		return nil
	},
}

var serverCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a server",
	RunE: func(cmd *cobra.Command, args []string) error {
		name, _ := cmd.Flags().GetString("name")
		ip, _ := cmd.Flags().GetString("ip")
		port, _ := cmd.Flags().GetInt("port")
		user, _ := cmd.Flags().GetString("user")
		key, _ := cmd.Flags().GetString("key")
		isLocal, _ := cmd.Flags().GetBool("is-local")

		if name == "" {
			return fmt.Errorf("--name flag is required")
		}
		if ip == "" {
			ip = "127.0.0.1"
		}
		if port == 0 {
			port = 22
		}
		if user == "" {
			user = "root"
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		server, err := c.CreateServer(&pkgclient.CreateServerRequest{
			Name:      name,
			IPAddress: ip,
			IsLocal:   isLocal,
			SSHHost:   ip,
			SSHPort:   port,
			SSHUser:   user,
			SSHKey:    key,
		})
		if err != nil {
			return fmt.Errorf("error creating server: %w", err)
		}

		if flagJSON {
			return outputJSON(server)
		}

		fmt.Printf("Server %s created successfully with ID: %s\n", server.Name, server.ID)
		return nil
	},
}

var serverDeleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a server",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		if err := c.DeleteServer(args[0]); err != nil {
			return fmt.Errorf("error deleting server: %w", err)
		}

		if flagJSON {
			return outputJSON(map[string]any{"id": args[0], "deleted": true})
		}

		fmt.Printf("Server %s deleted successfully\n", args[0])
		return nil
	},
}

var serverNetworkCmd = &cobra.Command{
	Use:   "network [id]",
	Short: "Show a server's outbound network settings",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		settings, err := c.GetServerNetworkSettings(args[0])
		if err != nil {
			return fmt.Errorf("error loading network settings: %w", err)
		}

		if flagJSON {
			return outputJSON(settings)
		}

		internet := "unknown"
		if settings.InternetAccess != nil {
			internet = "disabled"
			if *settings.InternetAccess {
				internet = "enabled"
			}
		}
		egress := "*"
		if len(settings.Egress) > 0 {
			egress = strings.Join(settings.Egress, ", ")
		}
		fmt.Printf("Server:           %s\n", args[0])
		fmt.Printf("Internet access:  %s\n", internet)
		fmt.Printf("Egress allowlist: %s\n", egress)
		if settings.OutboundIP != "" {
			fmt.Printf("Outbound gateway: %s\n", settings.OutboundIP)
		}
		if settings.OutboundMode != "" {
			fmt.Printf("Outbound mode:    %s\n", settings.OutboundMode)
		}
		if settings.Revision != "" {
			fmt.Printf("Revision:         %s\n", settings.Revision)
		}
		return nil
	},
}

var serverNetworkSetCmd = &cobra.Command{
	Use:   "set [id]",
	Short: "Update a server's outbound network settings",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		current, err := c.GetServerNetworkSettings(args[0])
		if err != nil {
			return fmt.Errorf("error loading network settings: %w", err)
		}
		internet := current.InternetAccess == nil || *current.InternetAccess
		if cmd.Flags().Changed("internet") {
			internet, _ = cmd.Flags().GetBool("internet")
		}
		egress := current.Egress
		if raw, _ := cmd.Flags().GetString("egress"); strings.TrimSpace(raw) != "" {
			egress = nil
			for _, entry := range strings.Split(raw, ",") {
				if trimmed := strings.ToLower(strings.TrimSpace(entry)); trimmed != "" {
					egress = append(egress, trimmed)
				}
			}
		}
		if confirm, _ := cmd.Flags().GetBool("confirm"); !confirm {
			return fmt.Errorf("refusing to change outbound settings without --confirm")
		}
		updated, err := c.UpdateServerNetworkSettings(args[0], &pkgclient.UpdateServerNetworkSettingsRequest{
			InternetAccess:         internet,
			ExpectedInternetAccess: current.InternetAccess == nil || *current.InternetAccess,
			Egress:                 egress,
			ExpectedRevision:       current.Revision,
			Confirm:                true,
		})
		if err != nil {
			return fmt.Errorf("error updating network settings: %w", err)
		}

		if flagJSON {
			return outputJSON(updated)
		}

		fmt.Printf("Network settings updated for server %s (%d egress entries)\n", args[0], len(updated.Egress))
		return nil
	},
}

func init() {
	serverCreateCmd.Flags().String("name", "", "Server name")
	serverCreateCmd.Flags().String("ip", "", "Server IP address")
	serverCreateCmd.Flags().Int("port", 0, "SSH port")
	serverCreateCmd.Flags().String("user", "", "SSH username")
	serverCreateCmd.Flags().String("key", "", "SSH key")
	serverCreateCmd.Flags().Bool("is-local", false, "Local Docker server")
	serverNetworkSetCmd.Flags().Bool("internet", true, "Outbound internet access")
	serverNetworkSetCmd.Flags().String("egress", "", "Comma-separated egress allowlist (replaces the current list)")
	serverNetworkSetCmd.Flags().Bool("confirm", false, "Confirm the outbound change")
	serverNetworkCmd.AddCommand(serverNetworkSetCmd)
	serverCmd.AddCommand(serverListCmd)
	serverCmd.AddCommand(serverGetCmd)
	serverCmd.AddCommand(serverCreateCmd)
	serverCmd.AddCommand(serverDeleteCmd)
	serverCmd.AddCommand(serverNetworkCmd)
	rootCmd.AddCommand(serverCmd)
}
