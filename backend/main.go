package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/docker/docker/client"
	"github.com/joho/godotenv"

	"codedock/backend/bootstrap"
	"codedock/backend/commands"
	"codedock/backend/configs"
	deploy "codedock/backend/internal/deployments"
	"codedock/backend/internal/monitoring/observability"
	"codedock/backend/internal/networking"

	"codedock/backend/internal/telemetry"
	"codedock/backend/internal/version"
)

var codedockVersion = version.Version

func main() {
	_ = godotenv.Load(".env")
	commands.Execute(codedockVersion, startServer, runMCP)
}

func startServer() {
	slog.Info("booting daemon", "version", codedockVersion, "os", runtime.GOOS, "arch", runtime.GOARCH)
	dataDir, db, vlt := commands.InitDataDir()
	defer db.Close()

	_, _ = db.Exec(`
		INSERT INTO servers (id, user_id, name, ip_address, status, is_local, ssh_transport, created_at, updated_at)
		VALUES ('local', 'system', 'Codedock Control Plane', '127.0.0.1', 'online', TRUE, 'direct', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (id) DO UPDATE SET name = 'Codedock Control Plane' WHERE servers.id = 'local' AND servers.name = 'Local Host'
	`)

	telemetry.Init()
	defer telemetry.Close()
	telemetry.Track("system", "daemon_start", map[string]any{
		"version": codedockVersion,
		"os":      runtime.GOOS,
		"arch":    runtime.GOARCH,
	})

	dockerClient, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		slog.Warn("Docker daemon connection warning", "err", err, "detail", "container deployment features disabled")
	}

	traefikMgr := networking.NewTraefikManager(dockerClient, config.Get().Security.TLSEmail)
	traefikLogDir := filepath.Join(dataDir, "traefik-logs")
	if abs, err := filepath.Abs(traefikLogDir); err == nil {
		traefikLogDir = abs
	}
	if err := os.MkdirAll(traefikLogDir, 0o755); err != nil {
		slog.Warn("failed to prepare Traefik log dir", "err", err)
	} else {
		traefikMgr.SetLogDir(traefikLogDir)
	}
	traefikDynamicDir := os.Getenv("CODEDOCK_TRAEFIK_DYNAMIC_DIR")
	if traefikDynamicDir == "" {
		traefikDynamicDir = networking.DynamicDir
	}
	if abs, err := filepath.Abs(traefikDynamicDir); err == nil {
		traefikDynamicDir = abs
	}
	traefikMgr.SetDynamicDir(traefikDynamicDir)
	if err := networking.EnsureTraefikErrorPages(traefikMgr.DynamicDir(), config.Get().Server.Port); err != nil {
		slog.Warn("failed to write Traefik error page config", "err", err)
	}
	if err := traefikMgr.EnsureTraefikRunning(context.Background()); err != nil {
		slog.Warn("failed to start Traefik proxy", "err", err)
	}

	if config.Get().Observability.Enabled {
		tsdbMgr := observability.NewTSDBManager(dockerClient)
		if err := tsdbMgr.EnsureTSDBRunning(context.Background()); err != nil {
			slog.Warn("failed to start TSDB", "err", err)
		}

		lokiMgr := observability.NewLokiManager(dockerClient)
		if err := lokiMgr.EnsureLokiRunning(context.Background()); err != nil {
			slog.Warn("failed to start Loki", "err", err)
		}

		metricsWorker := observability.NewMetricsWorker(dockerClient)
		metricsWorker.Start()

		logWorker := observability.NewLogWorker(dockerClient)
		logWorker.Start(context.Background())
	} else {
		slog.Info("observability stack disabled, skipping Loki and TSDB")
	}

	telemetry.StartTelemetryReporter(db, codedockVersion)

	host := config.Get().Server.Host
	port := fmt.Sprintf("%d", config.Get().Server.Port)
	addr := host + ":" + port

	deployer := deploy.NewDeployer(dockerClient, commands.NewDBDeployerStore(db, vlt))
	apiServer, err := bootstrap.New(bootstrap.Config{
		DB:             db,
		Vault:          vlt,
		Deployer:       deployer,
		TraefikManager: traefikMgr,
		DockerClient:   dockerClient,
		DataDir:        dataDir,
	})
	if err != nil {
		slog.Error("failed to initialize server", "err", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:    addr,
		Handler: apiServer.Handler(),
	}

	go func() {
		slog.Info("codedock server running", "addr", addr, "version", codedockVersion)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server forced to shutdown", "err", err)
	}

	slog.Info("server exited")
}

func runMCP() {
	slog.Info("starting MCP stdio server")
	_, db, vlt := commands.InitDataDir()
	defer db.Close()

	dockerClient, _ := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	deployer := deploy.NewDeployer(dockerClient, commands.NewDBDeployerStore(db, vlt))
	traefikMgr := networking.NewTraefikManager(dockerClient, config.Get().Security.TLSEmail)
	apiServer, err := bootstrap.New(bootstrap.Config{
		DB:             db,
		Vault:          vlt,
		Deployer:       deployer,
		TraefikManager: traefikMgr,
		DockerClient:   dockerClient,
	})
	if err != nil {
		slog.Error("failed to initialize server", "err", err)
		os.Exit(1)
	}

	if err := apiServer.StartMCPStdio(); err != nil {
		slog.Error("MCP server exited", "err", err)
		os.Exit(1)
	}
}
