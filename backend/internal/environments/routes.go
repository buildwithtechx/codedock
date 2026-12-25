package environments

import "github.com/labstack/echo/v4"

type RoutesConfig struct {
	EnvHandler *EnvironmentHandler
}

func RegisterRoutes(g *echo.Group, cfg RoutesConfig) {
	if cfg.EnvHandler != nil {
		g.POST("/projects/:id/environments", cfg.EnvHandler.Create)
		g.GET("/projects/:id/environments", cfg.EnvHandler.ListByProject)
		g.DELETE("/environments/:id", cfg.EnvHandler.Delete)
		g.GET("/projects/:id/env", cfg.EnvHandler.GetVars)
		g.POST("/projects/:id/env", cfg.EnvHandler.SetVars)
		g.PUT("/projects/:id/env", cfg.EnvHandler.SetVars)
	}
}
