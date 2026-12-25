package deployments

import (
	"codedock/backend/internal/utils"
	"github.com/labstack/echo/v4"
)

func extractRole(c echo.Context) (string, string, bool) {
	return utils.ExtractUser(c)
}

type RouteMiddleware struct {
	Admin              echo.MiddlewareFunc
	ServiceAuth        echo.MiddlewareFunc
	ServiceAdmin       echo.MiddlewareFunc
	ProjectAuth        echo.MiddlewareFunc
	ProjectAdmin       echo.MiddlewareFunc
	RequireProjectRole func(role string) echo.MiddlewareFunc
	RequireScope       func(scope string) echo.MiddlewareFunc
}

func withMw(mws ...echo.MiddlewareFunc) []echo.MiddlewareFunc {
	var active []echo.MiddlewareFunc
	for _, m := range mws {
		if m != nil {
			active = append(active, m)
		}
	}
	return active
}

func RegisterRoutes(
	apiGroup *echo.Group,
	authGroup *echo.Group,
	depHandler *DeploymentHandler,
	lifecycleHandler *LifecycleHandler,
	archiveHandler *ArchiveHandler,
	registryHandler *RegistryHandler,
	terminalHandler *TerminalHandler,
	mw RouteMiddleware,
) {
	// Deployments CRUD & inspection
	var readMw, triggerMw []echo.MiddlewareFunc
	if mw.RequireScope != nil {
		readMw = append(readMw, mw.RequireScope("deployments:read"))
		triggerMw = append(triggerMw, mw.RequireScope("deployments:trigger"))
	}

	if authGroup != nil && depHandler != nil {
		authGroup.GET("/deployments", depHandler.ListOrganizationDeployments, readMw...)
		authGroup.GET("/deployments/:id", depHandler.Get, readMw...)
		authGroup.GET("/projects/:id/deployments", depHandler.ListProjectDeployments, withMw(append(append([]echo.MiddlewareFunc{}, readMw...), mw.ProjectAuth)...)...)
		authGroup.GET("/services/:serviceId/deployments", depHandler.ListServiceDeployments, withMw(append(append([]echo.MiddlewareFunc{}, readMw...), mw.ServiceAuth)...)...)
		authGroup.GET("/services/:serviceId/previews", depHandler.ListPRPreviews, withMw(append(append([]echo.MiddlewareFunc{}, readMw...), mw.ServiceAuth)...)...)
		authGroup.GET("/services/:serviceId/metrics", depHandler.GetMetrics, withMw(append(append([]echo.MiddlewareFunc{}, readMw...), mw.ServiceAuth)...)...)

		var logsMw []echo.MiddlewareFunc
		if mw.RequireScope != nil {
			logsMw = append(logsMw, mw.RequireScope("logs:read"))
		}
		authGroup.GET("/deployments/:id/logs", depHandler.GetLogs, logsMw...)
		authGroup.GET("/deployments/:id/explain", depHandler.ExplainFailure, readMw...)
	}

	// Lifecycle operations
	if authGroup != nil && lifecycleHandler != nil {
		serviceDeployAuth := mw.ServiceAdmin
		if mw.ServiceAuth != nil {
			serviceDeployAuth = func(next echo.HandlerFunc) echo.HandlerFunc {
				return func(c echo.Context) error {
					if _, role, ok := extractRole(c); ok && (role == "token" || role == "api") {
						return mw.ServiceAuth(next)(c)
					}
					if mw.ServiceAdmin != nil {
						return mw.ServiceAdmin(next)(c)
					}
					return next(c)
				}
			}
		}
		projectDeployAuth := mw.ProjectAdmin
		if mw.ProjectAuth != nil {
			projectDeployAuth = func(next echo.HandlerFunc) echo.HandlerFunc {
				return func(c echo.Context) error {
					if _, role, ok := extractRole(c); ok && (role == "token" || role == "api") {
						return mw.ProjectAuth(next)(c)
					}
					if mw.ProjectAdmin != nil {
						return mw.ProjectAdmin(next)(c)
					}
					return next(c)
				}
			}
		}
		authGroup.GET("/projects/:id/deployments/admission", lifecycleHandler.GetAdmission, readMw...)
		authGroup.POST("/services/:serviceId/deploy", lifecycleHandler.Trigger, withMw(append(append([]echo.MiddlewareFunc{}, triggerMw...), serviceDeployAuth)...)...)
		authGroup.POST("/projects/:id/deploy", lifecycleHandler.TriggerProject, withMw(append(append([]echo.MiddlewareFunc{}, triggerMw...), projectDeployAuth)...)...)
		authGroup.POST("/deployments/:id/rollback", lifecycleHandler.Rollback, triggerMw...)
		authGroup.POST("/deployments/:id/retry", lifecycleHandler.Retry, triggerMw...)
		authGroup.POST("/deployments/:id/pin", lifecycleHandler.TogglePin, triggerMw...)
		authGroup.POST("/deployments/:id/cancel", lifecycleHandler.Cancel, triggerMw...)
	}

	// Archive deploy
	if authGroup != nil && archiveHandler != nil {
		authGroup.POST("/deploy/archive", archiveHandler.DeployArchive, triggerMw...)
	}

	// Registries
	if authGroup != nil && registryHandler != nil {
		authGroup.GET("/projects/:projectId/registries", registryHandler.List, withMw(mw.ProjectAdmin)...)
		authGroup.POST("/projects/:projectId/registries", registryHandler.Create, withMw(mw.ProjectAdmin)...)
		authGroup.DELETE("/projects/:projectId/registries/:id", registryHandler.Delete, withMw(mw.ProjectAdmin)...)
	}

	// Terminal WebSockets
	if terminalHandler != nil {
		targetGroup := apiGroup
		if targetGroup == nil {
			targetGroup = authGroup
		}
		if targetGroup != nil {
			targetGroup.GET("/ws/terminal/:id", terminalHandler.HandleWebSocket)
			targetGroup.GET("/ws/services/:id/terminal", terminalHandler.HandleWebSocket)
		}
	}
}
