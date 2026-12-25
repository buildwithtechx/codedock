package commands

import (
	"context"
	"fmt"
	"time"

	"codedock/backend/internal/databases"
	deploy "codedock/backend/internal/deployments"
)

func runDatabases(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: codedockd db:<command> [args]")
		fmt.Println("")
		fmt.Println("Commands:")
		fmt.Println("  list                  List all databases")
		fmt.Println("  show <id>             Show database details")
		fmt.Println("  create <name> <engine>  Create a database (--project required)")
		fmt.Println("  destroy <id>          Delete a database")
		return
	}

	_, db, vlt := InitDataDir()
	defer db.Close()

	dbRepo := databases.NewRepository(db, vlt)

	cmd := args[0]

	switch cmd {
	case "list":
		dbs, err := dbRepo.ListAll(context.Background(), "")
		if err != nil {
			exitError("Failed to list databases: %v", err)
		}
		if len(dbs) == 0 {
			fmt.Println("  No databases found.")
			return
		}
		for _, d := range dbs {
			status := d.Status
			if status == "" {
				status = "stopped"
			}
			fmt.Printf("  %s  %s  %s  port=%d  status=%s\n",
				shortID(d.ID), d.Name, d.Engine, d.Port, status)
		}

	case "show":
		if len(args) < 2 {
			exitError("Usage: codedockd db:show <id>")
		}
		d, err := dbRepo.GetByID(context.Background(), args[1])
		if err != nil {
			exitError("Database not found: %v", err)
		}
		fmt.Printf("  ID:       %s\n", d.ID)
		fmt.Printf("  Name:     %s\n", d.Name)
		fmt.Printf("  Engine:   %s\n", d.Engine)
		fmt.Printf("  Version:  %s\n", d.Version)
		fmt.Printf("  Port:     %d\n", d.Port)
		fmt.Printf("  Status:   %s\n", d.Status)
		fmt.Printf("  Project:  %s\n", d.ProjectID)
		fmt.Printf("  DNS:      %s\n", d.InternalDNS)
		fmt.Printf("  Username: %s\n", d.Username)
		fmt.Printf("  DB Name:  %s\n", d.DatabaseName)
		fmt.Printf("  Volume:   %s\n", d.VolumePath)

	case "create":
		if len(args) < 3 {
			exitError("Usage: codedockd db:create <name> <engine> --project <id>")
		}
		name := args[1]
		engine := args[2]
		projectID := ""
		version := ""
		for i := 3; i < len(args); i++ {
			switch args[i] {
			case "--project":
				if i+1 < len(args) {
					projectID = args[i+1]
					i++
				}
			case "--version":
				if i+1 < len(args) {
					version = args[i+1]
					i++
				}
			}
		}
		if projectID == "" {
			exitError("--project <id> is required")
		}

		engine = mapEngine(engine)
		port := defaultPortForEngine(engine)

		ctx := context.Background()
		dockerClient, err := connectDocker(ctx)
		if err != nil {
			exitError("%v", err)
		}
		defer dockerClient.Close()

		dbDeployer := databases.NewDockerDeployer(dockerClient, dbRepo, deploy.NewVolumeGate())
		dbService := databases.NewService(dbRepo, nil)

		database := &databases.Database{
			ProjectID:    projectID,
			Name:         name,
			Engine:       databases.DatabaseEngine(engine),
			Version:      version,
			Port:         port,
			Username:     "codedock",
			DatabaseName: "codedock",
		}
		created, err := dbService.CreateDatabase(ctx, database)
		if err != nil {
			exitError("Failed to create database: %v", err)
		}
		containerID, err := dbDeployer.SpinUp(ctx, created)
		if err != nil {
			created.Status = databases.DatabaseStatusError
			created.UpdatedAt = time.Now()
			_ = dbRepo.Update(ctx, created)
			exitError("Failed to provision database container: %v", err)
		}
		created.ContainerID = containerID
		created.Status = databases.DatabaseStatusRunning
		created.UpdatedAt = time.Now()
		if err := dbRepo.Update(ctx, created); err != nil {
			fmt.Printf("  ⚠️  Database container started, but failed to update metadata: %v\n", err)
		}
		fmt.Printf("✅ Database created and running: %s (%s %s, %s)\n", created.Name, created.Engine, created.Version, shortID(created.ID))
		fmt.Printf("   Connection: %s://%s:%s@%s:%d/%s\n",
			created.Engine, created.Username, created.Password, created.Name, created.Port, created.DatabaseName)

	case "destroy":
		if len(args) < 2 {
			exitError("Usage: codedockd db:destroy <id>")
		}
		ctx := context.Background()
		d, err := dbRepo.GetByID(ctx, args[1])
		if err != nil {
			exitError("Database not found: %v", err)
		}
		fmt.Printf("Are you sure you want to delete '%s' (%s %s)? (y/N): ", d.Name, d.Engine, shortID(d.ID))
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

		dbDeployer := databases.NewDockerDeployer(dockerClient, dbRepo, deploy.NewVolumeGate())
		dbService := databases.NewService(dbRepo, dbDeployer)
		if err := dbService.DeleteDatabase(ctx, args[1]); err != nil {
			exitError("Failed to delete database: %v", err)
		}
		fmt.Printf("✅ Database deleted: %s\n", d.Name)

	default:
		fmt.Printf("Unknown db command: %s\n", cmd)
		fmt.Println("Try: list, show <id>, create <name> <engine>, destroy <id>")
	}
}

func mapEngine(e string) string {
	switch e {
	case "postgres", "postgresql":
		return "postgres"
	case "mysql":
		return "mysql"
	case "mariadb":
		return "mariadb"
	case "redis":
		return "redis"
	case "mongo", "mongodb":
		return "mongodb"
	case "clickhouse":
		return "clickhouse"
	case "kafka":
		return "kafka"
	case "rabbitmq":
		return "rabbitmq"
	case "nats":
		return "nats"
	default:
		return e
	}
}

func defaultPortForEngine(e string) int {
	switch e {
	case "postgres":
		return 5432
	case "mysql", "mariadb":
		return 3306
	case "redis":
		return 6379
	case "mongodb":
		return 27017
	case "clickhouse":
		return 9000
	case "kafka":
		return 9092
	case "rabbitmq":
		return 5672
	case "nats":
		return 4222
	default:
		return 0
	}
}
