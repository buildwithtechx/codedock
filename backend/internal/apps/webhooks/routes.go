package webhooks

import "github.com/labstack/echo/v4"

func RegisterRoutes(g *echo.Group, h *WebhookHandler) {
	if h == nil {
		return
	}
	g.GET("/services/:id/webhooks", h.ListWebhooks)
	g.POST("/services/:id/webhooks", h.CreateWebhook)
	g.DELETE("/services/:id/webhooks/:webhookId", h.DeleteWebhook)

	g.GET("/services/:id/log-drains", h.ListLogDrains)
	g.POST("/services/:id/log-drains", h.CreateLogDrain)
	g.DELETE("/services/:id/log-drains/:drainId", h.DeleteLogDrain)
}
