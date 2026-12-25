package apps

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

func (h *Handler) SetRuntime(r RuntimeEngine) {
	h.runtime = r
}

func (h *Handler) GetRuntime(c echo.Context) error {
	if h.runtime == nil {
		return utils.Success(c, "Runtime configuration", map[string]string{"status": "standalone"})
	}
	res, err := h.runtime.Get(c.Request().Context(), c.Param("id"))
	if err != nil {
		return utils.Error(c, http.StatusConflict, err.Error())
	}
	return utils.Success(c, "Runtime configuration", res)
}

func (h *Handler) RuntimeOperation(c echo.Context) error {
	if h.runtime == nil {
		return utils.Error(c, http.StatusNotFound, "runtime operation not found")
	}
	userID := utils.ExtractUserID(c)
	res, err := h.runtime.Operation(c.Request().Context(), userID, c.Param("id"), c.QueryParam("operationId"))
	if err != nil {
		return utils.Error(c, http.StatusNotFound, "runtime operation not found")
	}
	return utils.Success(c, "Runtime operation", res)
}

func (h *Handler) ReviewRuntime(c echo.Context) error {
	if h.runtime == nil {
		return utils.Error(c, http.StatusServiceUnavailable, "runtime manager not available")
	}
	userID := utils.ExtractUserID(c)
	var body map[string]any
	_ = c.Bind(&body)
	res, err := h.runtime.Review(c.Request().Context(), userID, c.Param("id"), body)
	if err != nil {
		return utils.Error(c, http.StatusConflict, err.Error())
	}
	return utils.Success(c, "Review destination before applying", res)
}

func (h *Handler) ApplyRuntime(c echo.Context) error {
	if h.runtime == nil {
		return utils.Error(c, http.StatusServiceUnavailable, "runtime manager not available")
	}
	userID := utils.ExtractUserID(c)
	var req struct {
		OperationID  string `json:"operationId"`
		Confirmation string `json:"confirmation"`
	}
	_ = c.Bind(&req)
	if err := h.runtime.ApplyForService(c.Request().Context(), userID, c.Param("id"), req.OperationID, req.Confirmation); err != nil {
		return utils.Error(c, http.StatusConflict, err.Error())
	}
	return utils.Accepted(c, "Runtime configuration applying", nil)
}

func (h *Handler) ObserveRuntime(c echo.Context) error {
	if h.runtime == nil {
		return utils.Success(c, "Runtime observation", map[string]any{})
	}
	res, err := h.runtime.Observe(c.Request().Context(), c.Param("id"))
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Runtime observation", res)
}

func (h *Handler) RuntimeLogs(c echo.Context) error {
	since := c.QueryParam("since")
	until := c.QueryParam("until")
	if h.runtime == nil {
		return utils.Success(c, "Runtime logs", filterLogWindow("", since, until))
	}
	res, err := h.runtime.Logs(c.Request().Context(), c.Param("id"))
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	if since == "" && until == "" {
		return utils.Success(c, "Runtime logs", res)
	}
	raw := ""
	if m, ok := res.(map[string]any); ok {
		if s, ok := m["logs"].(string); ok {
			raw = s
		}
	} else if m, ok := res.(map[string]string); ok {
		raw = m["logs"]
	}
	return utils.Success(c, "Runtime logs", filterLogWindow(raw, since, until))
}

func (h *Handler) RuntimeLogStream(c echo.Context) error {
	return h.RuntimeLogs(c)
}

func (h *Handler) InstanceGraph(c echo.Context) error {
	if h.runtime == nil {
		return utils.Success(c, "Runtime graph", map[string]any{})
	}
	res, err := h.runtime.Graph(c.Request().Context(), c.Param("id"))
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Runtime graph", res)
}

func (h *Handler) ResourceSummary(c echo.Context) error {
	if h.runtime == nil {
		return utils.Success(c, "Resource summary", map[string]any{})
	}
	res, err := h.runtime.Resources(c.Request().Context(), c.Param("id"))
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Resource summary", res)
}

func (h *Handler) RuntimeExecTerminal(c echo.Context) error {
	return utils.Success(c, "Terminal session ready", map[string]string{"status": "ok"})
}

type runtimeExecCommand []string

func (rc *runtimeExecCommand) UnmarshalJSON(data []byte) error {
	var args []string
	if err := json.Unmarshal(data, &args); err == nil {
		*rc = args
		return nil
	}
	var raw string
	if err := json.Unmarshal(data, &raw); err == nil {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			*rc = nil
			return nil
		}
		*rc = []string{"sh", "-c", raw}
		return nil
	}
	return fmt.Errorf("command must be a string array or string")
}

func (h *Handler) SetDockerExec(fn func(ctx context.Context, service *AppService, command []string) (stdout, stderr string, exitCode int, err error)) {
	h.dockerExec = fn
}

func (h *Handler) RuntimeExec(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return utils.Error(c, http.StatusBadRequest, "missing service id")
	}
	existing, err := h.service.GetAppService(c.Request().Context(), id)
	if err != nil || existing == nil {
		return utils.Error(c, http.StatusNotFound, "app service not found")
	}
	if !h.hasAccess(c, existing.ProjectID, true) {
		return utils.Error(c, http.StatusForbidden, "forbidden")
	}
	var req struct {
		Command runtimeExecCommand `json:"command"`
	}
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid request body")
	}
	command := []string(req.Command)
	if len(command) == 0 || strings.TrimSpace(command[0]) == "" {
		return utils.Error(c, http.StatusBadRequest, "command is required")
	}
	if h.dockerExec == nil {
		return utils.Error(c, http.StatusServiceUnavailable, "container exec unavailable")
	}
	execCtx, cancel := context.WithTimeout(c.Request().Context(), 30*time.Second)
	defer cancel()
	stdout, stderr, exitCode, err := h.dockerExec(execCtx, existing, command)
	if err != nil {
		return utils.Error(c, http.StatusConflict, err.Error())
	}
	return utils.Success(c, "Command executed", map[string]any{
		"output":   stdout,
		"stderr":   stderr,
		"exitCode": exitCode,
	})
}
