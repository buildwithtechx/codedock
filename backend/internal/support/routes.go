package support

import "github.com/labstack/echo/v4"

func RegisterRoutes(authGroup *echo.Group, adminMw echo.MiddlewareFunc, h *SupportHandler) {
	if h == nil || authGroup == nil {
		return
	}
	var admin []echo.MiddlewareFunc
	if adminMw != nil {
		admin = append(admin, adminMw)
	}
	authGroup.GET("/cloud/support/session", h.GetSession)
	authGroup.GET("/cloud/support/mine", h.ListTickets)
	authGroup.POST("/cloud/support/mine", h.CreateTicket)
	authGroup.GET("/cloud/support/mine/:id", h.GetTicket)
	authGroup.POST("/cloud/support/mine/:id/replies", h.ReplyTicket)
	authGroup.PATCH("/cloud/support/mine/:id", h.UpdateStatus)

	authGroup.GET("/cloud/support/blocks", h.ListBlocks, admin...)
	authGroup.POST("/cloud/support/blocks", h.CreateBlock, admin...)
	authGroup.DELETE("/cloud/support/blocks/:key", h.DeleteBlock, admin...)
}
