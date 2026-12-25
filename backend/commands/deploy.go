package commands

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/docker/docker/client"
	"github.com/google/uuid"

	"codedock/backend/internal/apps"
	deploy "codedock/backend/internal/deployments"
	"codedock/backend/internal/environments"
	"codedock/backend/internal/projects"
	"codedock/backend/internal/settings"
	"codedock/backend/internal/utils"
)

func runDeploy(args []string) {
	dArgs := parseDeployArgs(args)

	if dArgs.gitURL == "" && dArgs.imageRef == "" && dArgs.archivePath == "" {
		exitError("Usage: codedockd deploy <dir|.> | <git-url> | --template <t> | --image <img> | --archive <file>")
	}

	count := 0
	for _, v := range []bool{dArgs.gitURL != "", dArgs.imageRef != "", dArgs.archivePath != ""} {
		if v {
			count++
		}
	}
	if count > 1 {
		exitError("Specify only one: Git URL, --image, or --archive")
	}

	if strings.HasPrefix(filepath.Base(dArgs.archivePath), "codedock-deploy-") {
		defer os.Remove(dArgs.archivePath)
	}

	dataDir, db, vlt := InitDataDir()
	defer db.Close()

	dockerClient, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		exitError("Failed to connect to Docker: %v", err)
	}

	envRepo := environments.NewEnvironmentRepo(db)
	appRepo := apps.NewAppServiceRepo(db)
	projectRepo := projects.NewProjectRepo(db, envRepo)
	settingsRepo := settings.NewSettingsRepo(db, vlt)

	appName := resolveAppName(dArgs.gitURL, dArgs.imageRef, dArgs.dirName)

	dArgs.projectID = selectOrCreateProject(projectRepo, dArgs.projectID)
	envID := setupEnvironment(envRepo, dArgs.projectID)
	svc := setupAppService(appRepo, dArgs.projectID, envID, appName, dArgs)

	deployer := deploy.NewDeployer(dockerClient, &DBDeployerStore{DB: db, Vault: vlt})

	performDeployment(deployer, dockerClient, svc, dArgs, dataDir)
	printDeploymentURL(settingsRepo, appName)
}

func selectOrCreateProject(projectRepo *projects.ProjectRepo, projectID string) string {
	if projectID != "" {
		return projectID
	}
	projList, _, _ := projectRepo.ListAll(context.Background(), "", 1000, 0)
	if len(projList) > 0 {
		fmt.Println("📁 Select a project for this deployment:")
		fmt.Println("  [0] Create a new project")
		for i, p := range projList {
			fmt.Printf("  [%d] %s (%s)\n", i+1, p.Name, shortID(p.ID))
		}
		for {
			fmt.Printf("Enter choice [0-%d]: ", len(projList))
			var choice int
			_, err := fmt.Scanln(&choice)
			if err != nil || choice < 0 || choice > len(projList) {
				fmt.Println("Invalid choice.")
				continue
			}
			if choice > 0 {
				fmt.Printf("📁 Using project: %s (%s)\n", projList[choice-1].Name, shortID(projList[choice-1].ID))
				return projList[choice-1].ID
			} else {
				break
			}
		}
	}

	defaultName := utils.GenerateRandomName()
	fmt.Printf("📁 New project name (press Enter to use '%s'): ", defaultName)
	var newName string
	fmt.Scanln(&newName)
	newName = strings.TrimSpace(newName)
	if newName == "" {
		newName = defaultName
	}
	p := &projects.ProjectConfig{
		ID:        uuid.New().String(),
		Name:      newName,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := projectRepo.Create(context.Background(), p); err != nil {
		exitError("Failed to create project: %v", err)
	}
	fmt.Printf("📁 Created project: %s (%s)\n", p.Name, shortID(p.ID))
	return p.ID
}

func setupEnvironment(envRepo *environments.EnvironmentRepo, projectID string) string {
	envs, _ := envRepo.ListByProject(context.Background(), projectID)
	if len(envs) > 0 {
		return envs[0].ID
	}
	env := &environments.EnvironmentConfig{
		ID:        uuid.New().String(),
		ProjectID: projectID,
		Name:      "production",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := envRepo.Create(context.Background(), env); err != nil {
		exitError("Failed to create environment: %v", err)
	}
	fmt.Println("  Created environment: production")
	return env.ID
}

func setupAppService(appRepo *apps.AppServiceRepo, projectID, envID, appName string, dArgs deployArgs) *apps.AppService {
	appList, _ := appRepo.ListByProject(context.Background(), projectID)
	for _, a := range appList {
		if a.Name == appName {
			fmt.Printf("📦 Using existing app: %s (%s)\n", appName, shortID(a.ID))
			return a
		}
	}

	svc := &apps.AppService{
		ID:            uuid.New().String(),
		ProjectID:     projectID,
		EnvironmentID: envID,
		Name:          appName,
		RepositoryURL: dArgs.gitURL,
		Branch:        dArgs.branch,
		RootDirectory: dArgs.rootDir,
		InternalPort:  dArgs.port,
		Status:        "created",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	if dArgs.imageRef != "" {
		svc.ImageRef = dArgs.imageRef
	}
	if err := appRepo.Create(context.Background(), svc); err != nil {
		exitError("Failed to create app: %v", err)
	}
	fmt.Printf("📦 Created app: %s (%s)\n", appName, shortID(svc.ID))
	return svc
}

func performDeployment(deployer *deploy.Deployer, dockerClient *client.Client, svc *apps.AppService, dArgs deployArgs, dataDir string) {
	switch {
	case dArgs.gitURL != "":
		cloneDir := filepath.Join(dataDir, "builds", svc.ID)
		_ = os.RemoveAll(cloneDir)
		_ = os.MkdirAll(cloneDir, 0o755)
		fmt.Printf("📥 Cloning %s (branch: %s)...\n", dArgs.gitURL, dArgs.branch)
		cloneCmd := exec.Command("git", "clone", "--depth", "1", "--branch", dArgs.branch, dArgs.gitURL, cloneDir)
		cloneCmd.Stdout = os.Stdout
		cloneCmd.Stderr = os.Stderr
		if err := cloneCmd.Run(); err != nil {
			exitError("Git clone failed: %v", err)
		}
		fmt.Println("🔨 Building and deploying...")
		srcDir := cloneDir
		if svc.RootDirectory != "" {
			srcDir = filepath.Join(cloneDir, svc.RootDirectory)
		}
		containerID, err := deployer.DeployAppService(context.Background(), svc, srcDir, os.Stdout)
		if err != nil {
			exitError("Deployment failed: %v", err)
		}
		fmt.Printf("\n✅ Deployed! Container: %s\n", containerID)

	case dArgs.imageRef != "":
		fmt.Printf("🐳 Deploying image %s...\n", dArgs.imageRef)
		containerID, err := deployer.DeployAppService(context.Background(), svc, "", os.Stdout)
		if err != nil {
			exitError("Image deploy failed: %v", err)
		}
		slog.Info("container started from image", "image", dArgs.imageRef, "containerID", containerID)
		fmt.Printf("\n✅ Deployed! Container: %s\n", containerID)

	case dArgs.archivePath != "":
		fmt.Printf("📦 Deploying archive %s...\n", dArgs.archivePath)
		archiveDir := filepath.Join(dataDir, "builds", svc.ID, "archive")
		_ = os.RemoveAll(archiveDir)
		_ = os.MkdirAll(archiveDir, 0o755)
		f, err := os.Open(dArgs.archivePath)
		if err != nil {
			exitError("Failed to open archive: %v", err)
		}
		if err := extractArchiveTo(archiveDir, f); err != nil {
			f.Close()
			exitError("Failed to extract archive: %v", err)
		}
		f.Close()

		srcDir := findSourceDir(archiveDir)
		fmt.Println("🔨 Building and deploying...")
		containerID, err := deployer.DeployAppService(context.Background(), svc, srcDir, os.Stdout)
		if err != nil {
			exitError("Deployment failed: %v", err)
		}
		fmt.Printf("\n✅ Deployed! Container: %s\n", containerID)
	}

	fmt.Printf("   App: %s (%s)\n", svc.Name, shortID(svc.ID))
}
