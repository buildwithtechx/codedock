package routes

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/ai"
	"codedock/backend/internal/config"
	"codedock/backend/internal/http/middleware"
	"codedock/backend/internal/mcp"
	"codedock/backend/internal/utils"
	"codedock/backend/internal/version"
)

func GetMeta(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]any{
		"name":    "codedock",
		"version": "v1.0.0",
		"capabilities": map[string]bool{
			"sseLogs": true,
			"push":    true,
			"actions": true,
			"apps":    true,
			"mcp":     true,
			"ai":      true,
		},
	})
}

func registerMcpAndAiRoutes(router *echo.Echo, authGroup *echo.Group, d Deps) {
	if d.MCPBridge != nil {
		d.MCPBridge.SetDispatcher(router)
	}

	mcp.RegisterOAuthProtectedResourceRoutes(router)

	v1Group := router.Group("/api/v1", d.AuthGuard.RequireAuth())
	groups := []*echo.Group{authGroup, v1Group}

	mcp.RegisterRoutes(groups, mcp.RoutesConfig{
		StreamableHTTP: func(c echo.Context) error {
			claims := middleware.GetUserClaimsFromContext(c.Request().Context())
			return d.MCPBridge.HandleStreamableHTTP(c, claims)
		},
		Catalog: func(c echo.Context) error {
			claims := middleware.GetUserClaimsFromContext(c.Request().Context())
			cloudEnabled := config.Get().Cloud.Enabled
			tools := mcp.FilterToolsForClaims(d.MCPBridge.Tools(), claims, cloudEnabled)
			return utils.Success(c, "MCP catalog loaded", map[string]any{
				"serverInfo": map[string]any{
					"name":     "codedock-mcp",
					"version":  version.Version,
					"protocol": "2025-06-18",
				},
				"tools":     tools,
				"prompts":   mcp.ListPrompts(),
				"resources": mcp.ListResources(),
			})
		},
		SSE:     d.HandleMCPSSE,
		Message: d.HandleMCPMessage,
	})

	aiHandler := ai.NewHandler(d.AISettingsService)
	ai.RegisterAssistantRoutes(groups, ai.AssistantRoutesConfig{
		ListResources: func(c echo.Context) error {
			items := ai.ListResources(c.Request().Context(), aiDeps(c, d, aiHandler))
			return utils.Success(c, "Resources loaded", items)
		},
		Chat: func(c echo.Context) error {
			var req ai.ChatRequest
			if err := c.Bind(&req); err != nil || len(req.Messages) == 0 {
				return utils.Error(c, http.StatusBadRequest, "Valid messages are required")
			}
			resp, err := ai.HandleChat(c.Request().Context(), req, dispatchMetaFromEcho(c), aiDeps(c, d, aiHandler))
			if err != nil {
				return utils.Error(c, http.StatusBadGateway, err.Error())
			}
			return utils.Success(c, "OK", resp)
		},
		ConfirmAction: func(c echo.Context) error {
			var body struct {
				ActionID string `json:"actionId"`
			}
			if err := c.Bind(&body); err != nil || body.ActionID == "" {
				return utils.Error(c, http.StatusBadRequest, "actionId is required")
			}
			res, err := ai.ConfirmAction(c.Request().Context(), body.ActionID, dispatchMetaFromEcho(c), aiDeps(c, d, aiHandler))
			if err != nil {
				return utils.Error(c, http.StatusNotFound, err.Error())
			}
			return utils.Success(c, "Action executed", res)
		},
	})
}

func aiDeps(c echo.Context, d Deps, aiHandler *ai.Handler) ai.Dependencies {
	deps := ai.Dependencies{
		Bridge:         d.MCPBridge,
		ProjectService: d.ProjectService,
		AppService:     d.AppService,
	}
	if d.MCPBridge != nil {
		deps.DBService = d.MCPBridge.DatabaseService()
	}
	if aiHandler != nil {
		deps.Settings, _ = aiHandler.GetRawSettings(c.Request().Context())
	}
	return deps
}

func dispatchMetaFromEcho(c echo.Context) mcp.DispatchMeta {
	return mcp.DispatchMeta{
		AuthHeader: c.Request().Header.Get("Authorization"),
		Cookies:    c.Request().Cookies(),
		OrgID:      c.Request().Header.Get("X-Organization-Id"),
		ClientIP:   c.RealIP(),
		UserAgent:  c.Request().UserAgent(),
	}
}
