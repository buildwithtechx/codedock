package routes

import (
	"github.com/labstack/echo/v4"

	"codedock/backend/configs"
	"codedock/backend/internal/adapters"
	aimod "codedock/backend/internal/ai"
	"codedock/backend/internal/auth"
	"codedock/backend/internal/billing"
	composemod "codedock/backend/internal/compose"
	"codedock/backend/internal/dns"
	compose "codedock/backend/internal/docker"
	"codedock/backend/internal/domains"
	"codedock/backend/internal/environments"
	cdkhttp "codedock/backend/internal/http"
	notifsmod "codedock/backend/internal/notifications"
	"codedock/backend/internal/organizations"
	"codedock/backend/internal/projects"
	"codedock/backend/internal/projects/canvas"
	settingsmodule "codedock/backend/internal/settings"
	systemmod "codedock/backend/internal/system"
	templatesmod "codedock/backend/internal/templates"
	"codedock/backend/internal/users"
)

func registerAuthRoutes(apiGroup, authGroup *echo.Group, d Deps) {
	uh := users.NewUserHandler(d.UserService, d.MailerService, d.AuditService)
	auth.RegisterAuthRoutes(apiGroup, authGroup, auth.AuthRouteDeps{
		AuthHandler:       d.AuthMod.AuthHandler,
		GetProfile:        uh.GetProfile,
		OAuthHandler:      d.AuthMod.OAuthHandler,
		DeviceFlowHandler: d.AuthMod.DeviceFlowHandler,
		PasskeyHandler:    d.AuthMod.PasskeyHandler,
		BootstrapCSRF:     cdkhttp.BootstrapCSRF,
		AuthRateLimit:     d.AuthRateLimiter.Middleware,
		OTPRateLimit:      d.OTPRateLimiter.Middleware,
		AdminAuth:         d.AuthGuard.RequireRole("admin"),
	})
}

func registerUserRoutes(apiGroup, authGroup *echo.Group, d Deps) {
	uh := users.NewUserHandler(d.UserService, d.MailerService, d.AuditService)
	users.RegisterRoutes(authGroup, uh, d.AuthMod.AuthHandler.AdminInviteUser, d.AuthGuard.RequireRole("admin"), d.OTPRateLimiter.Middleware)
	users.RegisterOnboardingRoutes(apiGroup, users.NewOnboardingHandler(d.UserService))
}

func registerProjectRoutes(apiGroup, authGroup *echo.Group, d Deps) {
	projectHandler := projects.NewHandler(d.ProjectService, d.ProjectSettingsService, d.OrgService)
	projectSettingsHandler := projects.NewProjectSettingsHandler(d.ProjectSettingsService)
	projectSettingsHandler.SetProjectRepo(d.ProjectRepo)

	projects.RegisterRoutes(authGroup, projects.RoutesConfig{
		Handler:         projectHandler,
		SettingsHandler: projectSettingsHandler,
		ProjectAuth:     d.RequireProjectRole(""),
		ProjectAdmin:    d.RequireProjectRole(organizations.MemberPermissionAdmin),
	})

	stackService := composemod.NewComposeStackService(composemod.NewComposeStackRepo(d.DB, d.Vault), &adapters.ComposeStackRuntimeAdapter{Rt: compose.NewStackRuntime(d.DockerClient)})
	stackService.BeforeDeployment = d.BackupService.BeforeProjectDeployment
	composemod.RegisterRoutes(authGroup, composemod.RoutesConfig{
		Handler: composemod.NewComposeStackHandler(&adapters.ComposeStackAdapter{Cs: stackService}),
	})

	tmplMgr, _ := compose.NewTemplateManager()
	oneClickService := templatesmod.NewOneClickService(tmplMgr, stackService, &adapters.TemplateEnvAdapter{Repo: d.EnvironmentRepo})
	templatesmod.RegisterRoutes(authGroup, templatesmod.RoutesConfig{
		Handler: templatesmod.NewOneClickHandler(&adapters.OneClickAdapter{Oc: oneClickService}),
	})

	canvas.RegisterRoutes(authGroup, canvas.NewCanvasHandler(&adapters.CanvasServiceAdapter{Cs: d.CanvasService}))

	envService := environments.NewEnvironmentService(d.EnvironmentRepo, d.EnvVarRepo)
	envHandler := environments.NewEnvironmentHandler(envService, &adapters.ProjectLookupAdapter{ProjectService: d.ProjectService}, environments.NewEnvSuggestionService(&adapters.EnvGitProviderAdapter{Ps: d.GitService}))
	environments.RegisterRoutes(authGroup, environments.RoutesConfig{
		EnvHandler: envHandler,
	})

	appAccess := &adapters.AppAccessChecker{Ps: d.ProjectService}
	dnsProviderService := dns.NewProviderService(&adapters.DNSSettingsAdapter{Repo: d.SettingsRepo})
	protectionService := domains.NewRouteProtectionService(d.RouteProtectionRepo, &adapters.ProjectLookupAdapter{ProjectService: d.ProjectService})
	routeRuleHandler := domains.NewRouteRuleHandler(domains.NewRouteRuleService(d.RouteRuleRepo), &adapters.ServiceCheckerAdapter{AppService: d.AppService})
	domainHandler := domains.NewDomainHandler(domains.NewDomainService(d.DomainRepo, dnsProviderService), appAccess, &adapters.DomainServiceLookupAdapter{AppRepo: d.AppRepo}, &adapters.ServerSettingsAdapter{Repo: d.SettingsRepo}, &adapters.AuditDomainAdapter{Audit: d.AuditService})
	domains.RegisterRoutes(authGroup, domains.RoutesConfig{
		Handler:           domainHandler,
		ProtectionHandler: domains.NewRouteProtectionHandler(protectionService),
		RouteRuleHandler:  routeRuleHandler,
		Middleware: domains.RouteMiddleware{
			RequireProjectRole: func(r string) echo.MiddlewareFunc { return d.RequireProjectRole(organizations.MemberPermission(r)) },
			RequireServiceRole: func(r string) echo.MiddlewareFunc { return d.RequireServiceRole(organizations.MemberPermission(r)) },
			RequireScope:       d.AuthGuard.RequireScope,
		},
	})
}

func registerOrganizationRoutes(authGroup *echo.Group, d Deps) {
	orgHandler := organizations.NewOrganizationHandler(d.OrgService, d.AuditService)
	organizations.RegisterRoutes(
		authGroup,
		orgHandler,
		d.AuthGuard.RequireOrgRole(organizations.MemberPermissionMember),
		d.AuthGuard.RequireOrgRole(organizations.MemberPermissionAdmin),
		d.AuthGuard.RequireOrgRole(organizations.MemberPermissionOwner),
	)
}

func registerSystemRoutes(apiGroup, authGroup *echo.Group, d Deps) {
	updaterService := systemmod.NewUpdaterService(d.SettingsRepo)
	systemHandler := systemmod.NewSystemHandler(
		&adapters.SystemServiceAdapter{Svc: systemmod.NewSystemService()},
		&adapters.SystemAdminFinderAdapter{UserRepo: d.UserRepo},
		&adapters.SystemTokenGenAdapter{TokenService: d.AuthMod.TokenService},
	)
	updaterHandler := systemmod.NewUpdaterHandler(&adapters.UpdaterServiceAdapter{Svc: updaterService})
	systemmod.RegisterRoutes(authGroup, apiGroup, systemmod.RoutesConfig{
		System:    systemHandler,
		Updater:   updaterHandler,
		AdminAuth: d.AuthGuard.RequireRole("admin"),
	})
}

func registerSettingsRoutes(apiGroup, authGroup *echo.Group, d Deps) {
	settingsHandler := settingsmodule.NewSettingsHandler(d.SettingsService)
	appearanceHandler := users.NewAppearanceHandler(d.UserRepo)
	settingsmodule.RegisterRoutes(apiGroup, authGroup, settingsHandler, d.AuthGuard.RequireRole("admin"), appearanceHandler)
	aimod.RegisterRoutes(authGroup, apiGroup, aimod.NewHandler(d.AISettingsService), d.AuthGuard.RequireRole("admin"), d.AIRateLimiter.Middleware)

	notifSettingsHandler := notifsmod.NewNotificationSettingsHandler(&adapters.NotifSettingsServiceAdapter{
		Svc:     d.NotifSettingsService,
		OrgRepo: d.OrgRepo,
	})
	notifsmod.RegisterRoutes(apiGroup, authGroup, notifsmod.NewNotificationHandler(&adapters.NotificationServiceAdapter{}), notifSettingsHandler, d.AuthGuard.RequireRole("admin"))
}

func registerBillingRoutes(apiGroup, authGroup *echo.Group, d Deps) {
	var billingHandler *billing.BillingHandler
	if config.Get().Cloud.Enabled {
		billingHandler = billing.NewBillingHandler(billing.NewBillingService(adapters.NewBillingUserAdapter(d.UserRepo)))
	}
	billing.RegisterRoutes(apiGroup, authGroup, billingHandler, config.Get().Cloud.Enabled)
}
