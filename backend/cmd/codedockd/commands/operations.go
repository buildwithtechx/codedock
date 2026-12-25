package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	"codedock/backend/internal/adapters"
	"codedock/backend/internal/deployments"
	"codedock/backend/internal/dns"
	"codedock/backend/internal/domains"
	"codedock/backend/internal/settings"
)

func runDeployments(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: codedockd deployment:<command> [args]")
		fmt.Println("")
		fmt.Println("Commands:")
		fmt.Println("  list --service <id>     List deployments for a service")
		fmt.Println("  show <id>               Show deployment details")
		fmt.Println("  logs <id>               View build logs for a deployment")
		return
	}

	_, db, _ := InitDataDir()
	defer db.Close()

	deployRepo := deployments.NewDeploymentRepository(db)

	serviceID := ""
	for i := 1; i < len(args); i++ {
		if args[i] == "--service" && i+1 < len(args) {
			serviceID = args[i+1]
		}
	}

	cmd := args[0]

	switch cmd {
	case "list":
		if serviceID == "" {
			exitError("--service <id> is required")
		}
		deps, total, err := deployRepo.ListByService(context.Background(), serviceID, 20, 0)
		if err != nil {
			exitError("Failed to list deployments: %v", err)
		}
		fmt.Printf("  %d deployments for service %s:\n", total, shortID(serviceID))
		for _, d := range deps {
			sha := shortID(d.CommitHash)
			fmt.Printf("  %s  %-10s  %s  %s  %s\n", shortID(d.ID), d.Status, d.CreatedAt.Format("2006-01-02 15:04"), d.Branch, sha)
		}

	case "show":
		if len(args) < 2 {
			exitError("Usage: codedockd deployment:show <id>")
		}
		d, err := deployRepo.GetByID(context.Background(), args[1])
		if err != nil {
			exitError("Deployment not found: %v", err)
		}
		fmt.Printf("  ID:         %s\n", d.ID)
		fmt.Printf("  Service:    %s\n", d.ServiceID)
		fmt.Printf("  Status:     %s\n", d.Status)
		fmt.Printf("  Branch:     %s\n", d.Branch)
		fmt.Printf("  Commit:     %s\n", d.CommitHash)
		fmt.Printf("  Message:    %s\n", d.CommitMessage)
		fmt.Printf("  Created:    %s\n", d.CreatedAt.Format("2006-01-02 15:04:05"))
		if d.BuildLogs != "" {
			fmt.Printf("  Build Logs: (use 'logs %s' to view)\n", shortID(d.ID))
		}

	case "logs":
		if len(args) < 2 {
			exitError("Usage: codedockd deployment:logs <deployment-id>")
		}
		d, err := deployRepo.GetByID(context.Background(), args[1])
		if err != nil {
			exitError("Deployment not found: %v", err)
		}
		if d.BuildLogs == "" {
			fmt.Println("  No build logs available for this deployment.")
			return
		}
		lines := strings.Split(d.BuildLogs, "\n")
		for _, line := range lines {
			fmt.Println(line)
		}

	default:
		fmt.Printf("Unknown deployment command: %s\n", cmd)
		fmt.Println("Try: list, show <id>, logs <id>")
	}
}

func runDomains(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: codedockd domain:<command> [args]")
		fmt.Println("")
		fmt.Println("Commands:")
		fmt.Println("  list --project <id>           List all domains for a project")
		fmt.Println("  add <domain> --project <id>   Add a custom domain")
		fmt.Println("  remove <id>                   Remove a domain")
		return
	}

	_, db, vlt := InitDataDir()
	defer db.Close()

	domainRepo := domains.NewDomainRepo(db)
	settingsRepo := settings.NewSettingsRepo(db, vlt)
	dnsProviderService := dns.NewProviderService(&adapters.DNSSettingsAdapter{Repo: settingsRepo})
	domainService := domains.NewDomainService(domainRepo, dnsProviderService)

	cmd := args[0]

	switch cmd {
	case "list":
		serviceID := ""
		for i := 1; i < len(args); i++ {
			if args[i] == "--service" && i+1 < len(args) {
				serviceID = args[i+1]
			}
		}
		if serviceID == "" {
			exitError("--service <id> is required")
		}
		domains, err := domainService.ListDomainsByService(context.Background(), serviceID)
		if err != nil {
			exitError("Failed to list domains: %v", err)
		}
		if len(domains) == 0 {
			fmt.Println("  No custom domains configured.")
			return
		}
		for _, d := range domains {
			fmt.Printf("  %s  %s\n", shortID(d.ID), d.DomainName)
		}

	case "add":
		if len(args) < 2 {
			exitError("Usage: codedockd domain:add <domain> --service <id>")
		}
		domain := args[1]
		serviceID := ""
		for i := 2; i < len(args); i++ {
			if args[i] == "--service" && i+1 < len(args) {
				serviceID = args[i+1]
			}
		}
		if serviceID == "" {
			exitError("--service <id> is required")
		}
		cfg := &domains.DomainConfig{
			ServiceID:  serviceID,
			DomainName: domain,
		}
		created, err := domainService.CreateDomain(context.Background(), cfg)
		if err != nil {
			exitError("Failed to add domain: %v", err)
		}
		if current := waitForDomainDNS(context.Background(), domainService, created.ID, 35*time.Second); current != nil {
			created = current
		}
		fmt.Printf("✅ Domain added: %s (%s, dns=%s)\n", created.DomainName, shortID(created.ID), created.DNSProvisionStatus)

	case "remove":
		if len(args) < 2 {
			exitError("Usage: codedockd domain:remove <id>")
		}
		domain, err := domainService.GetDomain(context.Background(), args[1])
		if err != nil {
			exitError("Failed to look up domain: %v", err)
		}
		if domain == nil {
			exitError("Domain not found: %s", args[1])
		}
		if err := domainService.DeleteDomain(context.Background(), args[1]); err != nil {
			exitError("Failed to remove domain: %v", err)
		}
		fmt.Printf("✅ Domain %s removed.\n", args[1])

	default:
		fmt.Printf("Unknown domain command: %s\n", cmd)
		fmt.Println("Try: list, add <domain>, remove <id>")
	}
}

func waitForDomainDNS(ctx context.Context, svc *domains.DomainService, id string, timeout time.Duration) *domains.DomainConfig {
	deadline := time.Now().Add(timeout)
	for {
		current, err := svc.GetDomain(ctx, id)
		if err != nil || current == nil || current.DNSProvisionStatus != domains.DNSProvisionStatusPending {
			return current
		}
		if time.Now().After(deadline) {
			return current
		}
		time.Sleep(100 * time.Millisecond)
	}
}
