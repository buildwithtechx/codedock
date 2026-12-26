package projects

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

func denyAPIToken(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if _, role, ok := utils.ExtractUser(c); ok && (role == "token" || role == "api") {
			return utils.Error(c, http.StatusForbidden, "api tokens cannot access this endpoint")
		}
		return next(c)
	}
}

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
		projectUserAuth := []echo.MiddlewareFunc{denyAPIToken}
		var tokenAdmin []echo.MiddlewareFunc
		if cfg.ProjectAuth != nil {
			projectUserAuth = append(projectUserAuth, cfg.ProjectAuth)
		}
		if cfg.ProjectAdmin != nil {
			tokenAdmin = append(tokenAdmin, cfg.ProjectAdmin)
		}
		g.GET("/projects/:projectId/tokens", cfg.SettingsHandler.ListTokens, tokenAdmin...)
		g.POST("/projects/:projectId/tokens", cfg.SettingsHandler.CreateToken, tokenAdmin...)
		g.DELETE("/projects/:projectId/tokens/:id", cfg.SettingsHandler.DeleteToken, tokenAdmin...)
		g.GET("/projects/:id/members", cfg.SettingsHandler.ListMembers, projectUserAuth...)
		g.POST("/projects/:id/members", cfg.SettingsHandler.AddMember, tokenAdmin...)
		g.DELETE("/projects/:id/members/:memberId", cfg.SettingsHandler.RemoveMember, tokenAdmin...)
		g.GET("/projects/:id/rollback-capacity", cfg.SettingsHandler.GetRollbackCapacity, projectUserAuth...)
		g.PATCH("/projects/:id/rollback-settings", cfg.SettingsHandler.UpdateRollbackSettings, tokenAdmin...)
	}
}
