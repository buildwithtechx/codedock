package routes

import (
	"context"
	"log/slog"

	"github.com/labstack/echo/v4"

	"codedock/backend/configs"
	"codedock/backend/internal/actions"
	"codedock/backend/internal/adapters"
	appsmod "codedock/backend/internal/apps"
	"codedock/backend/internal/apps/tasks"
	"codedock/backend/internal/audit"
	deploymentsmod "codedock/backend/internal/deployments"
	"codedock/backend/internal/dns"
	"codedock/backend/internal/dns/ingress"
	dockerplatform "codedock/backend/internal/docker"
	gitmod "codedock/backend/internal/git"
	cdkhttp "codedock/backend/internal/http"
	"codedock/backend/internal/notifications/chatapps"
	"codedock/backend/internal/organizations"
	"codedock/backend/internal/security"
	"codedock/backend/internal/support"
	"codedock/backend/internal/utils"
)

func registerAppRoutes(apiGroup, authGroup *echo.Group, d Deps) {
	appAccess := &adapters.AppAccessChecker{Ps: d.ProjectService}
	envLookup := &adapters.EnvLookupAdapter{Repo: d.EnvironmentRepo}
	appsHandler := appsmod.NewHandler(d.AppService, appAccess, envLookup)
	appsHandler.SetDeployer(&adapters.AppLifecycleDeployerAdapter{Ds: d.DeploymentService, AppService: d.AppService})
	appsHandler.SetDockerExec(func(ctx context.Context, svc *appsmod.AppService, command []string) (string, string, int, error) {
		primary := utils.NormalizeContainerName(svc.ID)
		target, err := dockerplatform.ResolveRunningContainer(ctx, d.DockerClient, primary, primary+"-1", svc.ContainerID)
		if err != nil {
			return "", "", 1, err
		}
		res, err := dockerplatform.ExecContainer(ctx, d.DockerClient, target, command, "", dockerplatform.DefaultExecMaxBytes)
		if err != nil {
			return "", "", 1, err
		}
		return res.Stdout, res.Stderr, res.ExitCode, nil
	})
	appVarHandler := appsmod.NewVariableHandler(d.AppService, appAccess)
	appVolumeHandler := appsmod.NewVolumeHandler(d.AppService, appAccess)
	appWebhookHandler := appsmod.NewWebhookHandler(d.AppService)
	autoscalingHandler := appsmod.NewAutoscalingHandler(d.AutoscalingService)

	appsmod.RegisterRoutes(authGroup, appsmod.RoutesConfig{
		Handler:            appsHandler,
		VariableHandler:    appVarHandler,
		VolumeHandler:      appVolumeHandler,
		WebhookHandler:     appWebhookHandler,
		AutoscalingHandler: autoscalingHandler,
	})
}

func registerDeploymentRoutes(apiGroup, authGroup *echo.Group, d Deps) {
	serviceAuth := d.RequireServiceRole("")

	deploymentHandler := deploymentsmod.NewDeploymentHandler(
		d.DeploymentService,
		&adapters.AppLookupAdapter{AppService: d.AppService},
		&adapters.ProjectLookupAdapter{ProjectService: d.ProjectService},
		&adapters.AIExplainerAdapter{Svc: d.AIAnalysisService},
		&adapters.PRPreviewLookupAdapter{Pr: d.PRPreviewService},
	)
	lifecycleHandler := deploymentsmod.NewLifecycleHandler(
		d.DeploymentService,
		&adapters.AppLookupAdapter{AppService: d.AppService},
		&adapters.AuditLoggerAdapter{Audit: d.AuditService},
	)
	registryRepo := deploymentsmod.NewRegistryRepository(d.DB)
	registryHandler := deploymentsmod.NewRegistryHandler(deploymentsmod.NewRegistryService(registryRepo))
	archiveHandler := deploymentsmod.NewArchiveHandler(
		deploymentsmod.NewArchiveService(d.DeploymentService),
		&adapters.ProjectLookupAdapter{ProjectService: d.ProjectService},
	)
	terminalHandler := deploymentsmod.NewTerminalHandler(
		d.DockerClient,
		d.AuthMod.TokenService,
		&adapters.AppLookupAdapter{AppService: d.AppService},
		&adapters.ProjectLookupAdapter{ProjectService: d.ProjectService},
		&adapters.UserStatusAdapter{Us: d.UserService},
	)
	terminalHandler.Targets = d.DeploymentService

	deploymentsmod.RegisterRoutes(
		apiGroup,
		authGroup,
		deploymentHandler,
		lifecycleHandler,
		archiveHandler,
		registryHandler,
		terminalHandler,
		deploymentsmod.RouteMiddleware{
			Admin:              d.AuthGuard.RequireRole("admin"),
			ServiceAuth:        serviceAuth,
			ServiceAdmin:       d.RequireServiceRole(organizations.MemberPermissionAdmin),
			ProjectAuth:        d.RequireProjectRole(""),
			ProjectAdmin:       d.RequireProjectRole(organizations.MemberPermissionAdmin),
			RequireProjectRole: func(r string) echo.MiddlewareFunc { return d.RequireProjectRole(organizations.MemberPermission(r)) },
			RequireScope:       d.AuthGuard.RequireScope,
		},
	)

	gitmod.RegisterRoutes(
		apiGroup,
		authGroup,
		gitmod.NewProvidersHandler(d.GitService),
		gitmod.NewInspectionHandler(d.GitService),
		gitmod.NewAppsHandler(d.GitAppsService),
		gitmod.NewWebhookHandler(d.WebhookDispatcher, d.WebhookDeliveryService, d.PRPreviewService, &adapters.GitServiceLookupAdapter{AppRepo: d.AppRepo}),
		gitmod.RouteMiddleware{
			Admin:              d.AuthGuard.RequireRole("admin"),
			RequireProjectRole: func(r string) echo.MiddlewareFunc { return d.RequireProjectRole(organizations.MemberPermission(r)) },
		},
	)
}

func registerMiscRoutes(router *echo.Echo, apiGroup, authGroup *echo.Group, d Deps) {
	apiGroup.GET("/meta", GetMeta)
	authGroup.GET("/docs/openapi.json", cdkhttp.ServeOpenAPISpec)

	securityVerifier, err := security.NewVerifier("")
	if err != nil {
		slog.Error("failed to initialize security verifier", "error", err)
	}
	securityDeployTrigger := &adapters.AppLifecycleDeployerAdapter{Ds: d.DeploymentService, AppService: d.AppService}
	securityService := security.NewSecurityService(d.DB, security.NewFeedManager(d.DB, securityVerifier, ""), nil, nil, nil, securityDeployTrigger)
	securityHandler := security.NewHandler(securityService)
	securityHandler.SetAccessChecker(&adapters.ProjectLookupAdapter{ProjectService: d.ProjectService})
	security.RegisterRoutes(authGroup, securityHandler)

	chatAppService := chatapps.NewService(chatapps.NewRepository(d.DB), d.Vault)
	chatapps.RegisterRoutes(apiGroup, authGroup, chatapps.NewHandler(chatAppService, chatapps.NewDispatcher(chatAppService, nil)))

	dns.RegisterRoutes(authGroup, dns.NewHandler(d.DNSService), d.AuthGuard.RequireRole("admin"))

	ingressAdapter := &adapters.IngressServiceAdapter{
		Repo:  ingress.NewIngressRepository(d.DB),
		CfSvc: ingress.NewCloudflareIngressService(nil),
	}
	ingress.RegisterRoutes(authGroup, ingress.NewIngressHandler(ingressAdapter), d.AuthGuard.RequireRole("admin"))

	if config.Get().Cloud.Enabled {
		actionsHandler := actions.NewActionsHandler(actions.NewRepository(d.DB))
		actionsHandler.SetAccessChecker(&adapters.ProjectLookupAdapter{ProjectService: d.ProjectService})
		actions.RegisterRoutes(authGroup, d.AuthGuard.RequireRole("admin"), actionsHandler, apiGroup)
		support.RegisterRoutes(authGroup, d.AuthGuard.RequireRole("admin"), support.NewSupportHandler(support.NewRepository(d.DB)))
	}

	scheduledTaskHandler := tasks.NewScheduledTaskHandler(
		&adapters.ScheduledTaskServiceAdapter{Svc: d.ScheduledTaskService},
		&adapters.ScheduledTaskAccessAdapter{AppService: d.AppService, ProjectService: d.ProjectService},
	)
	tasks.RegisterRoutes(authGroup, scheduledTaskHandler)

	auditLogHandler := audit.NewAuditLogHandler(d.AuditService)
	audit.RegisterRoutes(authGroup, auditLogHandler, d.AuthGuard.RequireRole("admin"))

	registerMcpAndAiRoutes(router, authGroup, d)
}
