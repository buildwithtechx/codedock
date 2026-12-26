package projects

import "github.com/labstack/echo/v4"

type RoutesConfig struct {
	Handler         *Handler
	SettingsHandler *ProjectSettingsHandler
	ProjectAuth     echo.MiddlewareFunc
	ProjectAdmin    echo.MiddlewareFunc
}

func RegisterRoutes(g *echo.Group, cfg RoutesConfig) {
	if cfg.Handler != nil {
		g.GET("/projects", cfg.Handler.ListProjects)
		g.POST("/projects", cfg.Handler.CreateProject)
		g.GET("/projects/:id", cfg.Handler.GetProject)
		g.DELETE("/projects/:id", cfg.Handler.DeleteProject)
	}

	if cfg.SettingsHandler != nil {
		var projectAuth, tokenAdmin []echo.MiddlewareFunc
		if cfg.ProjectAuth != nil {
			projectAuth = append(projectAuth, cfg.ProjectAuth)
		}
		if cfg.ProjectAdmin != nil {
			tokenAdmin = append(tokenAdmin, cfg.ProjectAdmin)
		}
		g.GET("/projects/:projectId/tokens", cfg.SettingsHandler.ListTokens, tokenAdmin...)
		g.POST("/projects/:projectId/tokens", cfg.SettingsHandler.CreateToken, tokenAdmin...)
		g.DELETE("/projects/:projectId/tokens/:id", cfg.SettingsHandler.DeleteToken, tokenAdmin...)
		g.GET("/projects/:id/members", cfg.SettingsHandler.ListMembers, projectAuth...)
		g.POST("/projects/:id/members", cfg.SettingsHandler.AddMember, tokenAdmin...)
		g.DELETE("/projects/:id/members/:memberId", cfg.SettingsHandler.RemoveMember, tokenAdmin...)
		g.GET("/projects/:id/rollback-capacity", cfg.SettingsHandler.GetRollbackCapacity, projectAuth...)
		g.PATCH("/projects/:id/rollback-settings", cfg.SettingsHandler.UpdateRollbackSettings, tokenAdmin...)
	}
}
