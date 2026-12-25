package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var dnsCmd = &cobra.Command{
	Use:   "dns",
	Short: "Manage DNS and ingress tunnels",
}

var ingressCmd = &cobra.Command{
	Use:   "ingress",
	Short: "Manage Cloudflare ingress tunnels",
}

var ingressListCmd = &cobra.Command{
	Use:   "list",
	Short: "List ingress tunnel connections",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		connections, err := c.ListIngressConnections()
		if err != nil {
			return fmt.Errorf("error listing ingress connections: %w", err)
		}

		if flagJSON {
			return outputJSON(connections)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ID\tSERVER\tNAME\tCONNECTOR\tSTATUS")
		for _, conn := range connections {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", conn.ID, conn.ServerID, conn.Name, conn.Connector, conn.Status)
		}
		return w.Flush()
	},
}

var ingressConnectCmd = &cobra.Command{
	Use:   "connect <server-id> <tunnel-name>",
	Short: "Connect a Cloudflare ingress tunnel to a server",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID := args[0]
		tunnelName := args[1]
		connector, _ := cmd.Flags().GetString("connector")
		if connector == "" {
			connector = "managed"
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		conn, err := c.ConnectIngress(serverID, tunnelName, connector)
		if err != nil {
			return fmt.Errorf("error connecting ingress: %w", err)
		}

		if flagJSON {
			return outputJSON(conn)
		}

		fmt.Printf("Ingress tunnel connected: %s (ID: %s, Status: %s)\n", conn.Name, conn.ID, conn.Status)
		return nil
	},
}

var ingressRetryCmd = &cobra.Command{
	Use:   "retry <id>",
	Short: "Retry reconciliation for an ingress tunnel",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		c, err := getClient()
		if err != nil {
			return err
		}
		conn, err := c.RetryIngress(id)
		if err != nil {
			return fmt.Errorf("error retrying ingress: %w", err)
		}

		if flagJSON {
			return outputJSON(conn)
		}

		fmt.Printf("Ingress reconciliation retried: %s (Status: %s)\n", conn.Name, conn.Status)
		return nil
	},
}

var ingressDisconnectCmd = &cobra.Command{
	Use:   "disconnect <id>",
	Short: "Disconnect an ingress tunnel",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		c, err := getClient()
		if err != nil {
			return err
		}
		if err := c.DisconnectIngress(id); err != nil {
			return fmt.Errorf("error disconnecting ingress: %w", err)
		}

		if flagJSON {
			return outputJSON(map[string]any{"id": id, "disconnected": true})
		}

		fmt.Printf("Ingress tunnel %s disconnected successfully\n", id)
		return nil
	},
}

func init() {
	ingressConnectCmd.Flags().String("connector", "managed", "Connector type (managed or existing)")

	ingressCmd.AddCommand(ingressListCmd)
	ingressCmd.AddCommand(ingressConnectCmd)
	ingressCmd.AddCommand(ingressRetryCmd)
	ingressCmd.AddCommand(ingressDisconnectCmd)

	dnsCmd.AddCommand(ingressCmd)
	rootCmd.AddCommand(dnsCmd)
}
