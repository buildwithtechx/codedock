package routes

import (
	"time"

	"github.com/labstack/echo/v4"

	"codedock/backend/configs"
	"codedock/backend/internal/adapters"
	"codedock/backend/internal/audit/operations"
	backupmodule "codedock/backend/internal/backups"
	modclusters "codedock/backend/internal/clusters"
	"codedock/backend/internal/databases"
	"codedock/backend/internal/http/middleware"
	modmigrations "codedock/backend/internal/imports"
	mailmodule "codedock/backend/internal/mail"
	modmonitoring "codedock/backend/internal/monitoring"
	"codedock/backend/internal/organizations"
	serversmod "codedock/backend/internal/servers"
	"codedock/backend/internal/servers/managed"
	"codedock/backend/internal/servers/networks"
	"codedock/backend/internal/servers/takeover"
)

func registerServerRoutes(apiGroup, authGroup *echo.Group, d Deps) {
	serversUserLookup := &adapters.ServerUserLookupAdapter{Users: d.UserRepo}
	serversService := serversmod.NewService(d.ServerRepo, serversUserLookup, d.SSHManager)
	serverAudit := &adapters.ServerAuditLoggerAdapter{Audit: &adapters.AuditDomainAdapter{Audit: d.AuditService}}
	serversHandler := serversmod.NewHandler(serversService, serverAudit)
	serversHandler.SetHostRunner(serversmod.NewDefaultHostRunner(d.SSHManager))

	takeoverRepo := takeover.NewTakeoverRepository(d.DB, d.Vault)
	takeoverCreator := &adapters.ProjectCreatorAdapter{Projects: d.ProjectRepo, Apps: d.AppRepo}
	takeoverService := takeover.NewTakeoverService(takeoverRepo, takeoverCreator)
	serversTakeoverHandler := takeover.NewTakeoverHandler(takeoverService, takeoverRepo)

	serversNetworksHandler := networks.NewServerNetworksHandler()
	serversWSHandler := serversmod.NewServerMetricsWSHandler(&adapters.ServerTokenValidatorAdapter{Tokens: d.AuthMod.TokenService}, serversService, serversUserLookup)
	managedHandler := managed.NewManagedHandler(nil)

	var cipher managed.SecretCipher
	if d.Vault != nil {
		cipher = d.Vault
	}
	workloadsService := managed.NewWorkloadsService(
		managed.NewWorkloadRepository(d.DB),
		&adapters.ServerSSHLookupAdapter{Repo: d.ServerRepo, Users: serversUserLookup, Orgs: d.OrgRepo},
		managed.NewSSHWorkloadExecutor(d.SSHManager),
		cipher,
	)
	workloadsHandler := managed.NewWorkloadsHandler(workloadsService)

	serversmod.RegisterRoutes(apiGroup, authGroup, serversmod.RoutesConfig{
		Handler:          serversHandler,
		ManagedHandler:   managedHandler,
		WorkloadsHandler: workloadsHandler,
		TakeoverHandler:  serversTakeoverHandler,
		NetworksHandler:  serversNetworksHandler,
		WSHandler:        serversWSHandler,
		Middleware: serversmod.RouteMiddleware{
			ServerRead:  d.AuthGuard.RequireScope("server:read"),
			ServerWrite: d.AuthGuard.RequireScope("server:write"),
			Admin:       d.AuthGuard.RequireRole("admin"),
			OrgMember:   d.AuthGuard.RequireOrgRole(organizations.MemberPermissionMember),
			OrgAdmin:    d.AuthGuard.RequireOrgRole(organizations.MemberPermissionAdmin),
		},
	})
}

func registerClusterRoutes(group *echo.Group, d Deps) {
	clusterHandler := modclusters.NewHandler(&adapters.ClusterServiceAdapter{
		Service:    d.ClusterService,
		Operations: d.OperationService,
	})
	clusterDataHandler := modclusters.NewDataHandler(&adapters.ClusterDataServiceAdapter{
		Service: d.ClusterDataService,
	})

	modclusters.RegisterRoutes(group, modclusters.RoutesConfig{
		Handler:     clusterHandler,
		DataHandler: clusterDataHandler,
		Middleware: modclusters.RouteMiddleware{
			Admin:          d.AuthGuard.RequireRole("admin"),
			DatabaseManage: d.AuthGuard.RequireScope("database:manage"),
		},
	})
}

func registerDatabaseRoutes(authGroup *echo.Group, d Deps) {
	databases.RegisterRoutes(authGroup, databases.NewHandler(d.DatabaseService), d.AuthGuard.RequireScope)
}

func registerMailRoutes(authGroup *echo.Group, d Deps) {
	mailHandler := mailmodule.NewHandler(mailmodule.NewService(mailmodule.NewRepository(d.DB, d.Vault)), nil, nil)
	mailmodule.RegisterRoutes(authGroup, mailHandler)
}

func registerMigrationRoutes(apiGroup, authGroup *echo.Group, d Deps) {
	migrationService := modmigrations.NewBundleService(d.DB, d.DBRepo, d.DataDir, config.Get().Database.URL)
	lifecycleHandler := modmigrations.NewLifecycleHandler(nil)
	bundleHandler := modmigrations.NewBundleHandler(
		&adapters.MigrationBundleAdapter{Service: migrationService},
		&adapters.MigrationUserCounterAdapter{Users: d.UserRepo},
		middleware.NewRateLimiter(5, time.Minute),
	)

	modmigrations.RegisterRoutes(apiGroup, authGroup, modmigrations.RoutesConfig{
		LifecycleHandler: lifecycleHandler,
		BundleHandler:    bundleHandler,
		Middleware: modmigrations.RouteMiddleware{
			OrgMember:   d.AuthGuard.RequireOrgRole("member"),
			OrgAdmin:    d.AuthGuard.RequireOrgRole("admin"),
			ServerRead:  d.AuthGuard.RequireScope("server:read"),
			ServerWrite: d.AuthGuard.RequireScope("server:write"),
			Admin:       d.AuthGuard.RequireRole("admin"),
		},
	})
}

func registerBackupRoutes(authGroup *echo.Group, d Deps) {
	operationHandler := operations.NewOperationHandler(&adapters.OperationsServiceAdapter{Svc: d.OperationService})
	operations.RegisterRoutes(authGroup, operationHandler, d.AuthGuard.RequireScope("backup:read"), d.AuthGuard.RequireScope("backup:write"))

	backupHandler := backupmodule.NewHandler(d.BackupService)
	backupHandler.SetOperations(&adapters.BackupOperationsAdapter{Service: d.OperationService})
	backupmodule.RegisterRoutes(authGroup, backupHandler, backupmodule.RouteMiddleware{
		Admin:          d.AuthGuard.RequireRole("admin"),
		BackupRead:     d.AuthGuard.RequireScope("backup:read"),
		BackupWrite:    d.AuthGuard.RequireScope("backup:write"),
		DatabaseManage: d.AuthGuard.RequireScope("database:manage"),
	})
}

func registerAnalyticsRoutes(apiGroup, authGroup *echo.Group, d Deps) {
	wsHandler := modmonitoring.NewServiceLogsWSHandler(
		d.AuthMod.TokenService,
		&adapters.WSAccessCheckerAdapter{AppService: d.AppService, ProjectService: d.ProjectService},
		&adapters.WSUserValidatorAdapter{UserRepo: d.UserRepo},
	)
	wsHandler.Streams = d.DeploymentService

	analyticsHandler := modmonitoring.NewAnalyticsHandler(&adapters.AnalyticsServiceAdapter{Svc: d.AnalyticsService})
	attentionHandler := modmonitoring.NewAttentionHandler(&adapters.AttentionServiceAdapter{Svc: d.AttentionService})
	metricsHandler := modmonitoring.NewMetricsHandler(&adapters.MetricsServiceAdapter{Svc: d.MetricsService})
	logHandler := modmonitoring.NewLogHandler(&adapters.LogServiceAdapter{Svc: d.LogService})
	exampleHandler := modmonitoring.NewExampleHandler(&adapters.ExampleServiceAdapter{Svc: d.ExampleService})

	serviceAuth := func(next echo.HandlerFunc) echo.HandlerFunc {
		return d.AuthGuard.RequireScope("logs:read")(d.RequireServiceRole("")(next))
	}
	modmonitoring.RegisterRoutes(authGroup, apiGroup, modmonitoring.RoutesConfig{
		Analytics:     analyticsHandler,
		Attention:     attentionHandler,
		Metrics:       metricsHandler,
		Logs:          logHandler,
		ServiceLogsWS: wsHandler,
		Example:       exampleHandler,
		Middleware: modmonitoring.RouteMiddleware{
			OrgMember:   d.AuthGuard.RequireOrgRole("member"),
			OrgAdmin:    d.AuthGuard.RequireOrgRole("admin"),
			ReadScope:   d.AuthGuard.RequireScope("server:read"),
			WriteScope:  d.AuthGuard.RequireScope("server:write"),
			ServiceAuth: serviceAuth,
		},
	})
}
