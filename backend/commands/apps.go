package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/apps"
	deploy "codedock/backend/internal/deployments"
	"codedock/backend/internal/environments"
	"codedock/backend/internal/projects"
)

func runApps(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: codedockd apps:<command> [args]")
		fmt.Println("")
		fmt.Println("Commands:")
		fmt.Println("  list                  List all apps")
		fmt.Println("  show <id>             Show app details")
		fmt.Println("  create <name>         Create an app (set --project and optional --env, --port)")
		fmt.Println("  destroy <id>          Delete an app")
		return
	}

	_, db, vlt := InitDataDir()
	defer db.Close()

	appRepo := apps.NewAppServiceRepo(db)
	svcVarRepo := apps.NewServiceVarRepo(db, vlt)
	envRepo := environments.NewEnvironmentRepo(db)
	projectRepo := projects.NewProjectRepo(db, envRepo)

	cmd := args[0]

	switch cmd {
	case "list":
		projects, _, _ := projectRepo.ListAll(context.Background(), "", 1000, 0)
		for _, p := range projects {
			apps, _ := appRepo.ListByProject(context.Background(), p.ID)
			if len(apps) == 0 {
				fmt.Printf("  %s (%s): no apps\n", p.Name, shortID(p.ID))
				continue
			}
			fmt.Printf("  %s (%s):\n", p.Name, shortID(p.ID))
			for _, a := range apps {
				fmt.Printf("    ├─ %s  %s  port=%d  build=%s  status=%s\n",
					shortID(a.ID), a.Name, a.InternalPort, a.BuildEngine, a.Status)
			}
		}

	case "show":
		if len(args) < 2 {
			exitError("Usage: codedockd apps:show <id>")
		}
		app, err := appRepo.GetByID(context.Background(), args[1])
		if err != nil {
			exitError("App not found: %v", err)
		}
		fmt.Printf("  ID:        %s\n", app.ID)
		fmt.Printf("  Name:      %s\n", app.Name)
		fmt.Printf("  Project:   %s\n", app.ProjectID)
		fmt.Printf("  Env:       %s\n", app.EnvironmentID)
		fmt.Printf("  Port:      %d\n", app.InternalPort)
		fmt.Printf("  Status:    %s\n", app.Status)
		fmt.Printf("  Domain:    %s\n", app.Domain)
		fmt.Printf("  Build:     %s\n", app.BuildEngine)
		fmt.Printf("  Repo:      %s\n", app.RepositoryURL)
		fmt.Printf("  Branch:    %s\n", app.Branch)
		fmt.Printf("  Docker:    %s\n", app.DockerfilePath)
		vars, _ := svcVarRepo.ListByService(context.Background(), app.ID)
		if len(vars) > 0 {
			fmt.Printf("  Variables:\n")
			for _, v := range vars {
				fmt.Printf("    %s=%s\n", v.Key, v.Value)
			}
		}

	case "create":
		if len(args) < 2 {
			exitError("Usage: codedockd apps:create <name> --project <id> [--env <id>] [--port <n>]")
		}
		name := args[1]
		projectID := ""
		envID := ""
		port := 3000
		for i := 2; i < len(args); i++ {
			switch args[i] {
			case "--project":
				if i+1 < len(args) {
					projectID = args[i+1]
					i++
				}
			case "--env":
				if i+1 < len(args) {
					envID = args[i+1]
					i++
				}
			case "--port":
				if i+1 < len(args) {
					p, err := parseUint(args[i+1])
					if err == nil {
						port = p
					}
					i++
				}
			}
		}
		if projectID == "" {
			exitError("--project <id> is required")
		}

		if envID == "" {
			envs, _ := envRepo.ListByProject(context.Background(), projectID)
			if len(envs) > 0 {
				envID = envs[0].ID
			}
		}

		svc := &apps.AppService{
			ID:            uuid.New().String(),
			ProjectID:     projectID,
			EnvironmentID: envID,
			Name:          name,
			InternalPort:  port,
			Status:        "created",
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}
		if err := appRepo.Create(context.Background(), svc); err != nil {
			exitError("Failed to create app: %v", err)
		}
		fmt.Printf("✅ App created: %s (%s)\n", name, shortID(svc.ID))

	case "destroy":
		if len(args) < 2 {
			exitError("Usage: codedockd apps:destroy <id>")
		}
		ctx := context.Background()
		app, err := appRepo.GetByID(ctx, args[1])
		if err != nil {
			exitError("App not found: %v", err)
		}
		fmt.Printf("Are you sure you want to delete '%s' (%s)? (y/N): ", app.Name, shortID(app.ID))
		var confirm string
		fmt.Scanln(&confirm)
		if !isYes(confirm) {
			fmt.Println("Cancelled.")
			return
		}
		dockerClient, err := connectDocker(ctx)
		if err != nil {
			exitError("%v", err)
		}
		defer dockerClient.Close()
		deployer := deploy.NewDeployer(dockerClient, NewDBDeployerStore(db, vlt))
		if err := deployer.StopAppService(ctx, app); err != nil {
			exitError("Failed to stop and remove app containers: %v", err)
		}
		if err := appRepo.Delete(ctx, args[1]); err != nil {
			exitError("Failed to delete app: %v", err)
		}
		fmt.Printf("✅ App deleted: %s\n", app.Name)

	default:
		fmt.Printf("Unknown apps command: %s\n", cmd)
		fmt.Println("Try: list, show <id>, create <name>, destroy <id>")
	}
}

func isYes(s string) bool {
	s = strings.TrimSpace(strings.ToLower(s))
	return s == "y" || s == "yes"
}
