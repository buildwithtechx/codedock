package routes

import (
	"database/sql"
	"strconv"
	"strings"

	"github.com/docker/docker/client"
	"github.com/labstack/echo/v4"

	"codedock/backend/internal/adapters"
	aimod "codedock/backend/internal/ai"
	appsmod "codedock/backend/internal/apps"
	"codedock/backend/internal/apps/tasks"
	"codedock/backend/internal/audit"
	"codedock/backend/internal/audit/operations"
	"codedock/backend/internal/auth"
	backupmodule "codedock/backend/internal/backups"
	modclusters "codedock/backend/internal/clusters"
	"codedock/backend/internal/databases"
	deploymentsmod "codedock/backend/internal/deployments"
	"codedock/backend/internal/dns"
	"codedock/backend/internal/domains"
	"codedock/backend/internal/environments"
	gitmod "codedock/backend/internal/git"
	cdkhttp "codedock/backend/internal/http"
	"codedock/backend/internal/http/middleware"
	"codedock/backend/internal/mcp"
	modmonitoring "codedock/backend/internal/monitoring"
	"codedock/backend/internal/networking"
	notifsmod "codedock/backend/internal/notifications"
	"codedock/backend/internal/notifications/dispatch"
	"codedock/backend/internal/organizations"
	projectsmod "codedock/backend/internal/projects"
	"codedock/backend/internal/projects/canvas"
	"codedock/backend/internal/servers"
	settingsmodule "codedock/backend/internal/settings"
	"codedock/backend/internal/ssh"
	"codedock/backend/internal/users"
	"codedock/backend/internal/vault"
)

// Deps supplies all wired services, repositories, and middleware for HTTP route registration.
type Deps struct {
	DB           *sql.DB
	Vault        *vault.Vault
	DockerClient *client.Client
	DataDir      string
	MCPBridge    *mcp.Bridge
	AuthGuard    *middleware.AuthGuard

	AuthRateLimiter *middleware.RateLimiter
	OTPRateLimiter  *middleware.RateLimiter
	AIRateLimiter   *middleware.RateLimiter

	RequireProjectRole func(organizations.MemberPermission) echo.MiddlewareFunc
	RequireServiceRole func(organizations.MemberPermission) echo.MiddlewareFunc
	HandleMCPSSE       echo.HandlerFunc
	HandleMCPMessage   echo.HandlerFunc

	EnvironmentRepo     *environments.EnvironmentRepo
	ProjectRepo         *projectsmod.ProjectRepo
	AppRepo             *appsmod.AppServiceRepo
	DBRepo              databases.Repository
	SettingsRepo        settingsmodule.Repository
	EnvVarRepo          *projectsmod.EnvRepo
	UserRepo            users.UserRepository
	OrgRepo             organizations.OrganizationRepository
	ServerRepo          servers.Repository
	RouteRuleRepo       domains.RouteRuleRepository
	RouteProtectionRepo domains.RouteProtectionRepository
	DomainRepo          domains.DomainRepository

	SSHManager             *ssh.SSHManager
	ProjectService         *projectsmod.Service
	AppService             *appsmod.Service
	DatabaseService        *databases.Service
	NotifSettingsService   *notifsmod.NotificationSettingsService
	AISettingsService      *aimod.Service
	AIAnalysisService      *aimod.AnalysisService
	UserService            *users.UserService
	SettingsService        *settingsmodule.SettingsService
	AuditService           *audit.AuditService
	OrgService             *organizations.OrganizationService
	AuthMod                *auth.Module
	ProjectSettingsService *projectsmod.ProjectSettingsService
	ScheduledTaskService   *tasks.ScheduledTaskService
	CanvasService          *canvas.CanvasService
	GitService             *gitmod.ProviderService
	DeploymentService      *deploymentsmod.DeploymentService
	AutoscalingService     *appsmod.AutoscalingService
	OperationService       *operations.OperationService
	BackupService          *backupmodule.Service
	MailerService          *notifications.MailerService
	PRPreviewService       *gitmod.PRPreviewService
	DNSService             *dns.Service
	GitAppsService         *gitmod.GitAppsService
	WebhookDeliveryService *gitmod.WebhookDeliveryService
	WebhookDispatcher      *gitmod.WebhookDispatcher
	ClusterService         *modclusters.ClusterService
	ClusterDataService     *modclusters.ClusterDataService
	MetricsService         *modmonitoring.MetricsService
	AnalyticsService       *modmonitoring.Service
	AttentionService       *modmonitoring.AttentionManager
	LogService             *modmonitoring.LogService
	ExampleService         *modmonitoring.ExampleService
}

// Register mounts every HTTP, WebSocket, MCP, edge-auth, health, and SPA route.
func Register(router *echo.Echo, d Deps) {
	apiGroup := router.Group("/api")
	authGroup := apiGroup.Group("")
	authGroup.Use(d.AuthGuard.RequireAuth())

	registerAuthRoutes(apiGroup, authGroup, d)
	registerSystemRoutes(apiGroup, authGroup, d)
	registerUserRoutes(apiGroup, authGroup, d)
	registerProjectRoutes(apiGroup, authGroup, d)
	registerOrganizationRoutes(authGroup, d)
	registerServerRoutes(apiGroup, authGroup, d)
	registerMigrationRoutes(apiGroup, authGroup, d)
	registerAnalyticsRoutes(apiGroup, authGroup, d)
	registerDatabaseRoutes(authGroup, d)
	registerAppRoutes(apiGroup, authGroup, d)
	registerDeploymentRoutes(apiGroup, authGroup, d)
	registerBackupRoutes(authGroup, d)
	registerClusterRoutes(authGroup, d)
	registerSettingsRoutes(apiGroup, authGroup, d)
	registerMiscRoutes(router, apiGroup, authGroup, d)
	registerBillingRoutes(apiGroup, authGroup, d)
	registerMailRoutes(authGroup, d)

	// Health and environment endpoints
	settingsHandler := settingsmodule.NewSettingsHandler(d.SettingsService)
	router.GET("/healthz", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})
	router.GET("/health/env", settingsHandler.GetHealthEnv)
	apiGroup.GET("/health/env", settingsHandler.GetHealthEnv)

	// Branded proxy error pages served to Traefik errors middleware
	registerErrorPageRoute(router, d.SettingsService)

	// Edge Authentication for routes
	protectionService := domains.NewRouteProtectionService(d.RouteProtectionRepo, &adapters.ProjectLookupAdapter{ProjectService: d.ProjectService})
	edgeAuthHandler := domains.NewEdgeAuthHandler(protectionService)
	domains.RegisterEdgeAuthRoutes(router, edgeAuthHandler)

	// Dashboard Single Page Application fallback
	cdkhttp.SetupSPAFallback(router)
}

func registerErrorPageRoute(router *echo.Echo, settingsSvc *settingsmodule.SettingsService) {
	router.GET("/_codedock/errors/:status", func(c echo.Context) error {
		kind := c.Param("status")
		rawHost := c.Request().Header.Get("X-Forwarded-Host")
		if strings.TrimSpace(rawHost) == "" {
			rawHost = c.QueryParam("host")
		}
		if strings.TrimSpace(rawHost) == "" {
			rawHost = c.Request().Host
		}

		c.Response().Header().Set("Cache-Control", "no-store")
		c.Response().Header().Set("X-Content-Type-Options", "nosniff")
		c.Response().Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; font-src data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		if prefersJSON(c.Request().Header.Get("Accept")) {
			info := networking.ResolveErrorPage(kind, rawHost)
			return c.JSON(info.StatusCode, map[string]any{
				"status":  "error",
				"code":    info.StatusCode,
				"title":   info.Title,
				"message": info.Message,
				"host":    info.Host,
			})
		}

		customHTML := ""
		if settingsSvc != nil {
			if cfg, err := settingsSvc.GetSettings(c.Request().Context()); err == nil && cfg != nil {
				customHTML = cfg.ProxyErrorPage
			}
		}
		statusCode, body := networking.RenderErrorPage(kind, rawHost, customHTML)
		return c.HTML(statusCode, body)
	})
}

func prefersJSON(accept string) bool {
	if strings.TrimSpace(accept) == "" {
		return false
	}
	exactJSON, appWild, anyWild := -1.0, -1.0, -1.0
	exactHTML, textWild := -1.0, -1.0
	for _, part := range strings.Split(accept, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		segments := strings.Split(part, ";")
		mediaType := strings.ToLower(strings.TrimSpace(segments[0]))
		q := 1.0
		for _, param := range segments[1:] {
			param = strings.TrimSpace(param)
			if k, v, ok := strings.Cut(param, "="); ok && strings.EqualFold(strings.TrimSpace(k), "q") {
				if parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil && parsed >= 0 && parsed <= 1 {
					q = parsed
				} else {
					q = 0
				}
			}
		}
		switch mediaType {
		case "application/json":
			exactJSON = q
		case "application/*":
			appWild = q
		case "*/*":
			anyWild = q
		case "text/html":
			exactHTML = q
		case "text/*":
			textWild = q
		}
	}
	effective := func(exact, typeWild float64) float64 {
		if exact >= 0 {
			return exact
		}
		if typeWild >= 0 {
			return typeWild
		}
		if anyWild >= 0 {
			return anyWild
		}
		return 0
	}
	jsonQ := effective(exactJSON, appWild)
	htmlQ := effective(exactHTML, textWild)
	if jsonQ <= 0 {
		return false
	}
	return jsonQ > htmlQ
}
