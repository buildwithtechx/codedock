package actions

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

func denyAPIToken(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if _, role, ok := utils.ExtractUser(c); ok && (role == "token" || role == "api") {
			return utils.Error(c, http.StatusForbidden, "api tokens cannot access actions endpoints")
		}
		return next(c)
	}
}

func RegisterRoutes(authGroup *echo.Group, adminMw echo.MiddlewareFunc, h *ActionsHandler, apiGroup ...*echo.Group) {
	if h == nil {
		return
	}
	admin := []echo.MiddlewareFunc{denyAPIToken}
	if adminMw != nil {
		admin = append(admin, adminMw)
	}
	userOnly := []echo.MiddlewareFunc{denyAPIToken}

	authGroup.GET("/actions/workflows", h.ListWorkflows, userOnly...)
	authGroup.POST("/actions/workflows", h.CreateWorkflow, admin...)
	authGroup.POST("/actions/workflows/:id/dispatch", h.DispatchWorkflow, userOnly...)
	authGroup.DELETE("/actions/workflows/:id", h.DeleteWorkflow, admin...)

	authGroup.GET("/actions/runs", h.ListRuns, userOnly...)
	authGroup.GET("/actions/runs/:id", h.GetRun, userOnly...)
	authGroup.GET("/actions/runs/:id/jobs", h.ListRunJobs, userOnly...)
	authGroup.GET("/actions/runs/:id/events", h.ListRunEvents, userOnly...)
	authGroup.POST("/actions/runs/:id/retry", h.RetryRun, userOnly...)
	authGroup.POST("/actions/runs/:id/cancel", h.CancelRun, userOnly...)
	authGroup.DELETE("/actions/runs/:id", h.DeleteRun, admin...)

	authGroup.GET("/actions/runners", h.ListRunners, userOnly...)
	authGroup.POST("/actions/runners", h.CreateRunner, admin...)
	authGroup.POST("/actions/runners/inspect", h.InspectDestination, admin...)
	authGroup.DELETE("/actions/runners/:id", h.DeleteRunner, admin...)

	authGroup.POST("/actions/runners/:id/sessions", h.CreateRunnerSession, admin...)
	authGroup.POST("/actions/runners/:id/commands", h.EnqueueCommand, admin...)

	runnerGroup := authGroup
	if len(apiGroup) > 0 && apiGroup[0] != nil {
		runnerGroup = apiGroup[0]
	}
	runnerGroup.POST("/actions/runners/:id/sessions/:sessionId/heartbeat", h.HeartbeatRunnerSession, h.RequireRunnerSession)
	runnerGroup.POST("/actions/runners/:id/commands/lease", h.LeaseCommands, h.RequireRunnerSession)
	runnerGroup.POST("/actions/runners/:id/commands/:commandId/complete", h.CompleteCommand, h.RequireRunnerSession)
}
