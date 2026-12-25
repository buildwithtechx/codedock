package bootstrap

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/docker/docker/client"
	"github.com/labstack/echo/v4"
	"github.com/mark3labs/mcp-go/server"

	"codedock/backend/configs"
	appsmod "codedock/backend/internal/apps"
	backup "codedock/backend/internal/backups/storage"
	deploy "codedock/backend/internal/deployments"
	cdkhttp "codedock/backend/internal/http"
	"codedock/backend/internal/http/middleware"
	"codedock/backend/internal/mcp"
	"codedock/backend/internal/networking"
	notifications "codedock/backend/internal/notifications/dispatch"
	"codedock/backend/internal/organizations"
	projectsmod "codedock/backend/internal/projects"
	"codedock/backend/internal/ssh"
	"codedock/backend/internal/support"
	"codedock/backend/internal/users"
	"codedock/backend/internal/utils"
	"codedock/backend/internal/vault"
	cron "codedock/backend/jobs"
	"codedock/backend/listeners"
	"codedock/backend/routes"
)

// Config encapsulates parameters required to bootstrap the Codedock application.
type Config struct {
	DB             *sql.DB
	Vault          *vault.Vault
	Deployer       *deploy.Deployer
	TraefikManager *networking.TraefikManager
	DockerClient   *client.Client
	DataDir        string
}

// App represents the central composition container for Codedock.
type App struct {
	router         *echo.Echo
	db             *sql.DB
	vault          *vault.Vault
	dataDir        string
	deployer       *deploy.Deployer
	traefikManager *networking.TraefikManager
	dockerClient   *client.Client
	mcpBridge      *mcp.Bridge
	authGuard      *middleware.AuthGuard
	cronManager    *cron.CronManager
	backupManager  *backup.BackupManager
	sshManager     *ssh.SSHManager
	projectService *projectsmod.Service
	appService     *appsmod.Service
}

// New initializes the entire application dependency graph, executes startup
// recovery, sets up event listeners, and mounts domain HTTP routes.
func New(cfg Config) (*App, error) {
	if cfg.Deployer != nil && cfg.DataDir != "" {
		if err := recoverRollouts(cfg.Deployer, cfg.DataDir); err != nil {
			return nil, err
		}
	}

	services, err := initServices(cfg)
	if err != nil {
		return nil, err
	}

	if err := runRecovery(context.Background(), services); err != nil {
		return nil, err
	}

	a := &App{
		router:         cdkhttp.NewRouter(),
		db:             cfg.DB,
		vault:          cfg.Vault,
		dataDir:        cfg.DataDir,
		deployer:       cfg.Deployer,
		traefikManager: cfg.TraefikManager,
		dockerClient:   cfg.DockerClient,
		mcpBridge:      services.bridge,
		authGuard:      services.authGuard,
		cronManager:    services.cronManager,
		backupManager:  services.backupManager,
		sshManager:     services.sshManager,
		projectService: services.projectService,
		appService:     services.appService,
	}

	configureBindings(a, services)
	accessLogPath := ""
	if cfg.TraefikManager != nil {
		accessLogPath = cfg.TraefikManager.AccessLogPath()
	}
	listeners.Configure(listeners.Deps{
		SettingsRepo:        services.settingsRepo,
		CronManager:         services.cronManager,
		DeploymentListeners: services.deploymentListeners,
		SSHManager:          services.sshManager,
		DispatcherService:   services.dispatcherService,
		BackupManager:       services.backupManager,
		BackupService:       services.backupService,
		DeploymentService:   services.deploymentService,
		Autoscaler:          services.autoscaler,
		TrafficRepo:         services.trafficRepo,
		AnalyticsService:    services.analyticsService,
		AccessLogPath:       accessLogPath,
	})
	if config.Get().Cloud.Enabled && cfg.DB != nil && services.dispatcherService != nil {
		supportRepo := support.NewRepository(cfg.DB)
		support.NewOutboxWorker(supportRepo, func(_ context.Context, msg *support.CloudSupportMessageRecord) error {
			return services.dispatcherService.Send(&notifications.NotificationEvent{
				EventType: "support_message",
				Level:     "info",
				Title:     "Support update (" + msg.TicketID + ")",
				Message:   msg.Body,
			})
		}).Start(context.Background())
	}
	a.wireRoutes(services)

	return a, nil
}

func (a *App) wireRoutes(services *appServices) {
	routes.Register(a.router, routes.Deps{
		DB:                     a.db,
		Vault:                  a.vault,
		DockerClient:           a.dockerClient,
		DataDir:                a.dataDir,
		MCPBridge:              a.mcpBridge,
		AuthGuard:              a.authGuard,
		AuthRateLimiter:        services.authRateLimiter,
		OTPRateLimiter:         services.otpRateLimiter,
		AIRateLimiter:          services.aiRateLimiter,
		RequireProjectRole:     a.RequireProjectRole,
		RequireServiceRole:     a.RequireServiceRole,
		HandleMCPSSE:           a.HandleMCPSSE,
		HandleMCPMessage:       a.HandleMCPMessage,
		EnvironmentRepo:        services.environmentRepo,
		ProjectRepo:            services.projectRepo,
		AppRepo:                services.appRepo,
		DBRepo:                 services.dbRepo,
		SettingsRepo:           services.settingsRepo,
		EnvVarRepo:             services.envVarRepo,
		UserRepo:               services.userRepo,
		OrgRepo:                services.orgRepo,
		ServerRepo:             services.serverRepo,
		RouteRuleRepo:          services.routeRuleRepo,
		RouteProtectionRepo:    services.routeProtectionRepo,
		DomainRepo:             services.domainRepo,
		SSHManager:             services.sshManager,
		ProjectService:         services.projectService,
		AppService:             services.appService,
		DatabaseService:        services.databaseService,
		NotifSettingsService:   services.notifSettingsService,
		AISettingsService:      services.aiSettingsService,
		AIAnalysisService:      services.aiAnalysisService,
		UserService:            services.userService,
		SettingsService:        services.settingsService,
		AuditService:           services.auditService,
		OrgService:             services.orgService,
		AuthMod:                services.authMod,
		ProjectSettingsService: services.projectSettingsService,
		ScheduledTaskService:   services.scheduledTaskService,
		CanvasService:          services.canvasService,
		GitService:             services.gitService,
		DeploymentService:      services.deploymentService,
		AutoscalingService:     services.autoscalingService,
		OperationService:       services.operationService,
		BackupService:          services.backupService,
		MailerService:          services.mailerService,
		PRPreviewService:       services.prPreviewService,
		DNSService:             services.dnsService,
		GitAppsService:         services.gitAppsService,
		WebhookDeliveryService: services.webhookDeliveryService,
		WebhookDispatcher:      services.webhookDispatcher,
		ClusterService:         services.clusterService,
		ClusterDataService:     services.clusterDataService,
		MetricsService:         services.metricsService,
		AnalyticsService:       services.analyticsService,
		AttentionService:       services.attentionService,
		LogService:             services.logService,
		ExampleService:         services.exampleService,
	})
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.router.ServeHTTP(w, r)
}

func (a *App) Handler() http.Handler {
	return a.router
}

func (a *App) Router() *echo.Echo {
	return a.router
}

func (a *App) Bridge() *mcp.Bridge {
	return a.mcpBridge
}

func (a *App) StartMCPStdio() error {
	mcpServer := a.mcpBridge.MCPServer()
	return server.ServeStdio(mcpServer)
}

func (a *App) HandleMCPSSE(c echo.Context) error {
	a.mcpBridge.SSEServer().SSEHandler().ServeHTTP(c.Response().Writer, c.Request())
	return nil
}

func (a *App) HandleMCPMessage(c echo.Context) error {
	a.mcpBridge.SSEServer().MessageHandler().ServeHTTP(c.Response().Writer, c.Request())
	return nil
}

func (a *App) RequireProjectRole(permission organizations.MemberPermission) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			user := middleware.GetUserClaimsFromContext(c.Request().Context())
			if user == nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
			}
			project := c.Param("projectId")
			if project == "" {
				project = c.Param("id")
			}
			if user.Role == "token" || user.Role == "api" {
				selected, _ := c.Get("project_id").(string)
				if selected == "" || selected != project {
					return echo.NewHTTPError(http.StatusForbidden, "token does not have access to this project")
				}
				if permission != "" && permission != organizations.MemberPermissionMember {
					return echo.NewHTTPError(http.StatusForbidden, "api tokens cannot perform administrative actions")
				}
				return next(c)
			}
			if selected, ok := c.Get("project_id").(string); ok && selected != "" && selected != project {
				return echo.NewHTTPError(http.StatusForbidden, "token does not have access to this project")
			}
			if !a.projectService.HasPermission(c.Request().Context(), project, user.UserID, users.UserRole(user.Role), permission) {
				return echo.NewHTTPError(http.StatusForbidden, "project permission required")
			}
			return next(c)
		}
	}
}

func (a *App) RequireServiceRole(minPermission organizations.MemberPermission) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			serviceID := c.Param("serviceId")
			if serviceID == "" {
				serviceID = c.Param("id")
			}
			if serviceID == "" {
				return next(c)
			}

			userClaims := middleware.GetUserClaimsFromContext(c.Request().Context())
			if userClaims == nil {
				return utils.Error(c, 401, "unauthorized")
			}
			if userClaims.Role == users.UserRoleAdmin || userClaims.Role == users.UserRoleOwner {
				return next(c)
			}

			svc, err := a.appService.GetAppService(c.Request().Context(), serviceID)
			if err != nil || svc == nil {
				return utils.Error(c, 404, "service not found")
			}

			if userClaims.Role == "token" || userClaims.Role == "api" {
				if c.Get("project_id") != svc.ProjectID {
					return utils.Error(c, 403, "api token not authorized for this project")
				}
				if minPermission != "" && minPermission != organizations.MemberPermissionMember {
					return utils.Error(c, 403, "api tokens cannot perform admin/owner actions")
				}
				return next(c)
			}

			if !a.projectService.HasPermission(c.Request().Context(), svc.ProjectID, userClaims.UserID, userClaims.Role, minPermission) {
				return utils.Error(c, 403, "insufficient project permissions")
			}
			return next(c)
		}
	}
}
