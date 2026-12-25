package actions

import "github.com/labstack/echo/v4"

func RegisterRoutes(authGroup *echo.Group, adminMw echo.MiddlewareFunc, h *ActionsHandler, apiGroup ...*echo.Group) {
	if h == nil {
		return
	}
	var admin []echo.MiddlewareFunc
	if adminMw != nil {
		admin = append(admin, adminMw)
	}

	authGroup.GET("/actions/workflows", h.ListWorkflows)
	authGroup.POST("/actions/workflows", h.CreateWorkflow, admin...)
	authGroup.POST("/actions/workflows/:id/dispatch", h.DispatchWorkflow)
	authGroup.DELETE("/actions/workflows/:id", h.DeleteWorkflow, admin...)

	authGroup.GET("/actions/runs", h.ListRuns)
	authGroup.GET("/actions/runs/:id", h.GetRun)
	authGroup.GET("/actions/runs/:id/jobs", h.ListRunJobs)
	authGroup.GET("/actions/runs/:id/events", h.ListRunEvents)
	authGroup.POST("/actions/runs/:id/retry", h.RetryRun)
	authGroup.POST("/actions/runs/:id/cancel", h.CancelRun)
	authGroup.DELETE("/actions/runs/:id", h.DeleteRun, admin...)

	authGroup.GET("/actions/runners", h.ListRunners)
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
