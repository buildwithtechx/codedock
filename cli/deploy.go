package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/spf13/cobra"

	pkgclient "codedock/cli/client"
)

var (
	deployProjectID string
	deployAppName   string
)

var deployCmd = &cobra.Command{
	Use:   "deploy [path|service-id]",
	Short: "Deploy a local directory or trigger deployment for an existing service",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := "."
		if len(args) > 0 {
			target = args[0]
		}

		fi, err := os.Stat(target)
		if err == nil && fi.IsDir() {
			return runLocalDirectoryDeploy(target)
		}

		if len(args) == 1 {
			return runServiceTriggerDeploy(args[0])
		}

		return fmt.Errorf("specified target %q is not a valid directory or service ID", target)
	},
}

func runLocalDirectoryDeploy(targetDir string) error {
	absDir, err := filepath.Abs(targetDir)
	if err != nil {
		return fmt.Errorf("invalid target directory: %w", err)
	}

	c, err := getClient()
	if err != nil {
		return err
	}

	projectID := deployProjectID
	if projectID == "" {
		projects, err := c.ListProjects()
		if err != nil {
			return fmt.Errorf("failed to list projects: %w", err)
		}
		if len(projects) > 0 {
			projectID = projects[0].ID
		} else {
			p, err := c.CreateProject(&pkgclient.CreateProjectRequest{
				Name:        "default-project",
				Description: "Default Project",
			})
			if err != nil {
				return fmt.Errorf("failed to create project: %w", err)
			}
			projectID = p.ID
		}
	}

	appName := deployAppName
	if appName == "" {
		appName = filepath.Base(absDir)
	}

	if !flagJSON {
		fmt.Printf("Packaging local directory: %s...\n", absDir)
	}
	tmpArchive := filepath.Join(os.TempDir(), fmt.Sprintf("codedock-cli-%s.tar.gz", uuid.New().String()[:8]))
	if err := createTarGzArchive(absDir, tmpArchive); err != nil {
		return fmt.Errorf("failed to package archive: %w", err)
	}
	defer os.Remove(tmpArchive)

	if !flagJSON {
		fmt.Printf("Deploying %s to Codedock...\n", appName)
	}
	res, err := c.DeployArchive(projectID, appName, tmpArchive)
	if err != nil {
		return fmt.Errorf("deployment failed: %w", err)
	}

	if flagJSON {
		return outputJSON(res)
	}

	fmt.Println("Deployment complete!")
	fmt.Printf("   App Name:  %s\n", res.AppName)
	fmt.Printf("   App ID:    %s\n", res.AppID)
	fmt.Printf("   Container: %s\n", res.ContainerID)
	return nil
}

func runServiceTriggerDeploy(serviceID string) error {
	c, err := getClient()
	if err != nil {
		return err
	}

	if !flagJSON {
		fmt.Printf("Triggering deployment for service %s...\n", serviceID)
	}
	deployment, err := c.TriggerDeployment(serviceID)
	if err != nil {
		return fmt.Errorf("failed to trigger deployment: %w", err)
	}

	if flagJSON {
		return outputJSON(deployment)
	}

	fmt.Println("Deployment started!")
	fmt.Printf("ID: %s\n", deployment.ID)
	fmt.Printf("Status: %s\n", deployment.Status)
	fmt.Printf("To check status, run: codedock status %s\n", serviceID)
	return nil
}

func init() {
	deployCmd.Flags().StringVarP(&deployProjectID, "project", "p", "", "Target project ID")
	deployCmd.Flags().StringVarP(&deployAppName, "name", "n", "", "App name override")
	rootCmd.AddCommand(deployCmd)
}
