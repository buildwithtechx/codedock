package projects

import "github.com/labstack/echo/v4"

type RoutesConfig struct {
	Handler         *Handler
	SettingsHandler *ProjectSettingsHandler
}

func RegisterRoutes(g *echo.Group, cfg RoutesConfig) {
	if cfg.Handler != nil {
		g.GET("/projects", cfg.Handler.ListProjects)
		g.POST("/projects", cfg.Handler.CreateProject)
		g.GET("/projects/:id", cfg.Handler.GetProject)
		g.DELETE("/projects/:id", cfg.Handler.DeleteProject)
	}

	if cfg.SettingsHandler != nil {
		g.GET("/projects/:projectId/tokens", cfg.SettingsHandler.ListTokens)
		g.POST("/projects/:projectId/tokens", cfg.SettingsHandler.CreateToken)
		g.DELETE("/projects/:projectId/tokens/:id", cfg.SettingsHandler.DeleteToken)
		g.GET("/projects/:id/members", cfg.SettingsHandler.ListMembers)
		g.POST("/projects/:id/members", cfg.SettingsHandler.AddMember)
		g.DELETE("/projects/:id/members/:memberId", cfg.SettingsHandler.RemoveMember)
		g.GET("/projects/:id/rollback-capacity", cfg.SettingsHandler.GetRollbackCapacity)
		g.PATCH("/projects/:id/rollback-settings", cfg.SettingsHandler.UpdateRollbackSettings)
	}
}
