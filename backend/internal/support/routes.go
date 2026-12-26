package support

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

func denyAPIToken(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if _, role, ok := utils.ExtractUser(c); ok && (role == "token" || role == "api") {
			return utils.Error(c, http.StatusForbidden, "api tokens cannot access support endpoints")
		}
		return next(c)
	}
}

func RegisterRoutes(authGroup *echo.Group, adminMw echo.MiddlewareFunc, h *SupportHandler) {
	if h == nil || authGroup == nil {
		return
	}
	admin := []echo.MiddlewareFunc{denyAPIToken}
	if adminMw != nil {
		admin = append(admin, adminMw)
	}
	userOnly := []echo.MiddlewareFunc{denyAPIToken}

	authGroup.GET("/cloud/support/session", h.GetSession, userOnly...)
	authGroup.GET("/cloud/support/mine", h.ListTickets, userOnly...)
	authGroup.POST("/cloud/support/mine", h.CreateTicket, userOnly...)
	authGroup.GET("/cloud/support/mine/:id", h.GetTicket, userOnly...)
	authGroup.POST("/cloud/support/mine/:id/replies", h.ReplyTicket, userOnly...)
	authGroup.PATCH("/cloud/support/mine/:id", h.UpdateStatus, userOnly...)

	authGroup.GET("/cloud/support/blocks", h.ListBlocks, admin...)
	authGroup.POST("/cloud/support/blocks", h.CreateBlock, admin...)
	authGroup.DELETE("/cloud/support/blocks/:key", h.DeleteBlock, admin...)
}
