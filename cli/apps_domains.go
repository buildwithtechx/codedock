package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	pkgclient "codedock/cli/client"
	"github.com/spf13/cobra"
)

var domainsCmd = &cobra.Command{
	Use:   "domains",
	Short: "Manage application domains",
}

var domainsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List domains for a service",
	RunE: func(cmd *cobra.Command, args []string) error {
		serviceID, _ := cmd.Flags().GetString("service")
		if serviceID == "" {
			return fmt.Errorf("--service flag is required")
		}

		c, err := getClient()
		if err != nil {
			return err
		}
		domains, err := c.ListDomains(serviceID)
		if err != nil {
			return fmt.Errorf("error listing domains: %w", err)
		}

		if flagJSON {
			return outputJSON(domains)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "ID\tDOMAIN_NAME\tPATH_PREFIX\tSSL_STATUS\tREDIRECT_TO")
		for _, domain := range domains {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", domain.ID, domain.DomainName, domain.PathPrefix, domain.SSLCertStatus, domain.RedirectTo)
		}
		return w.Flush()
	},
}

var domainsAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a domain to a service",
	RunE: func(cmd *cobra.Command, args []string) error {
		serviceID, _ := cmd.Flags().GetString("service")
		domainName, _ := cmd.Flags().GetString("domain")
		if serviceID == "" || domainName == "" {
			return fmt.Errorf("--service and --domain flags are required")
		}

		redirectTo, _ := cmd.Flags().GetString("redirect")
		pathPrefix, _ := cmd.Flags().GetString("prefix")

		c, err := getClient()
		if err != nil {
			return err
		}
		req := &pkgclient.DomainConfig{
			DomainName: domainName,
			ServiceID:  serviceID,
			RedirectTo: redirectTo,
			PathPrefix: pathPrefix,
		}

		created, err := c.AddDomain(serviceID, req)
		if err != nil {
			return fmt.Errorf("error adding domain: %w", err)
		}

		if flagJSON {
			return outputJSON(created)
		}

		fmt.Printf("Domain %s added successfully with ID: %s\n", created.DomainName, created.ID)
		return nil
	},
}

var domainsRemoveCmd = &cobra.Command{
	Use:   "remove [id]",
	Short: "Remove a domain",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		if err := c.RemoveDomain(args[0]); err != nil {
			return fmt.Errorf("error removing domain: %w", err)
		}

		if flagJSON {
			return outputJSON(map[string]any{"id": args[0], "removed": true})
		}

		fmt.Printf("Domain %s removed successfully\n", args[0])
		return nil
	},
}

func init() {
	domainsListCmd.Flags().StringP("service", "s", "", "Service ID (required)")

	domainsAddCmd.Flags().StringP("service", "s", "", "Service ID (required)")
	domainsAddCmd.Flags().StringP("domain", "d", "", "Domain name (required)")
	domainsAddCmd.Flags().String("redirect", "", "Redirect To URL")
	domainsAddCmd.Flags().String("prefix", "", "Path Prefix")

	domainsCmd.AddCommand(domainsListCmd, domainsAddCmd, domainsRemoveCmd)
	appsCmd.AddCommand(domainsCmd)
}
