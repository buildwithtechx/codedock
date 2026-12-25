package apps

import (
	"github.com/labstack/echo/v4"

	"codedock/backend/internal/apps/autoscaling"
	"codedock/backend/internal/apps/vars"
	"codedock/backend/internal/apps/volumes"
	"codedock/backend/internal/apps/webhooks"
)

type RoutesConfig struct {
	Handler            *Handler
	VariableHandler    *VariableHandler
	VolumeHandler      *VolumeHandler
	WebhookHandler     *WebhookHandler
	AutoscalingHandler *AutoscalingHandler
}

func RegisterRoutes(g *echo.Group, cfg RoutesConfig) {
	if cfg.Handler != nil {
		g.GET("/services", cfg.Handler.ListAll)
		g.GET("/projects/:id/services", cfg.Handler.ListByProject)
		g.GET("/environments/:id/services", cfg.Handler.ListByEnvironment)
		g.POST("/environments/:id/services", cfg.Handler.Create)
		g.GET("/services/:id", cfg.Handler.Get)
		g.PUT("/services/:id", cfg.Handler.Update)
		g.DELETE("/services/:id", cfg.Handler.Delete)

		// Lifecycle & Build
		g.POST("/services/:id/stop", cfg.Handler.StopService)
		g.POST("/services/:id/restart", cfg.Handler.RestartService)
		g.POST("/services/:id/redeploy", cfg.Handler.RedeployService)
		g.PUT("/services/:id/build", cfg.Handler.UpdateBuildSettings)

		// Runtime updates
		g.GET("/projects/:id/runtime-updates", cfg.Handler.CheckProjectRuntimeUpdates)
		g.POST("/projects/:id/runtime-updates", cfg.Handler.ApplyProjectRuntimeUpdates)
		g.GET("/services/:id/runtime-updates", cfg.Handler.CheckAppRuntimeUpdates)
		g.POST("/services/:id/runtime-updates", cfg.Handler.ApplyAppRuntimeUpdates)

		// Runtime operations & observation
		g.GET("/services/:id/runtime", cfg.Handler.GetRuntime)
		g.GET("/services/:id/runtime/operation", cfg.Handler.RuntimeOperation)
		g.POST("/services/:id/runtime/review", cfg.Handler.ReviewRuntime)
		g.POST("/services/:id/runtime/apply", cfg.Handler.ApplyRuntime)
		g.GET("/services/:id/runtime/observe", cfg.Handler.ObserveRuntime)
		g.GET("/services/:id/runtime/logs", cfg.Handler.RuntimeLogs)
		g.GET("/services/:id/runtime/logs/stream", cfg.Handler.RuntimeLogStream)
		g.GET("/services/:id/runtime/graph", cfg.Handler.InstanceGraph)
		g.GET("/services/:id/runtime/resources", cfg.Handler.ResourceSummary)
		g.GET("/services/:id/runtime/exec-terminal", cfg.Handler.RuntimeExecTerminal)
		g.POST("/services/:id/runtime/exec", cfg.Handler.RuntimeExec)
	}

	if cfg.VariableHandler != nil {
		vars.RegisterRoutes(g, cfg.VariableHandler)
	}

	if cfg.VolumeHandler != nil {
		volumes.RegisterRoutes(g, cfg.VolumeHandler)
	}

	if cfg.WebhookHandler != nil {
		webhooks.RegisterRoutes(g, cfg.WebhookHandler)
	}

	if cfg.AutoscalingHandler != nil {
		autoscaling.RegisterRoutes(g, cfg.AutoscalingHandler)
	}
}
