package actions

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *ActionsHandler) ListRunJobs(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	jobs, err := h.repo.ListJobsByRun(c.Request().Context(), c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]any{"jobs": jobs})
}

func (h *ActionsHandler) ListRunEvents(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	events, err := h.repo.ListEventsByRun(c.Request().Context(), c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]any{"events": events})
}

func (h *ActionsHandler) CreateRunnerSession(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	var req struct {
		Capabilities json.RawMessage `json:"capabilities"`
	}
	_ = c.Bind(&req)
	rawToken := make([]byte, 24)
	_, _ = rand.Read(rawToken)
	token := hex.EncodeToString(rawToken)
	sum := sha256.Sum256([]byte(token))
	now := time.Now().UTC()
	sess := &ActionRunnerSession{
		ID:               "ars-" + uuid.NewString()[:8],
		RunnerID:         c.Param("id"),
		TokenHash:        hex.EncodeToString(sum[:]),
		Status:           "active",
		CapabilitiesJSON: jsonOrEmpty(req.Capabilities),
		LastHeartbeatAt:  now,
		ExpiresAt:        now.Add(24 * time.Hour),
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := h.repo.CreateRunnerSession(c.Request().Context(), sess); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusCreated, map[string]any{
		"session": sess,
		"token":   token,
	})
}

func (h *ActionsHandler) HeartbeatRunnerSession(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	var req struct {
		Status       string          `json:"status"`
		Capabilities json.RawMessage `json:"capabilities"`
	}
	_ = c.Bind(&req)
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "active"
	}
	now := time.Now().UTC()
	ok, err := h.repo.HeartbeatRunnerSession(c.Request().Context(), c.Param("sessionId"), c.Param("id"), status, req.Capabilities, now, now.Add(24*time.Hour))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "runner session not found")
	}
	return c.JSON(http.StatusOK, map[string]any{"ok": true, "heartbeatAt": now.Format(time.RFC3339)})
}

func (h *ActionsHandler) EnqueueCommand(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	var req struct {
		RunID   string          `json:"runId"`
		JobID   string          `json:"jobId"`
		Kind    string          `json:"kind"`
		Payload json.RawMessage `json:"payload"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	kind := strings.TrimSpace(req.Kind)
	if kind == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "command kind is required")
	}
	now := time.Now().UTC()
	cmd := &ActionCommandRecord{
		ID:          "cmd-" + uuid.NewString()[:8],
		RunnerID:    c.Param("id"),
		RunID:       strings.TrimSpace(req.RunID),
		JobID:       strings.TrimSpace(req.JobID),
		Kind:        kind,
		PayloadJSON: jsonOrEmpty(req.Payload),
		Status:      "pending",
		ResultJSON:  json.RawMessage(`{}`),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := h.repo.CreateCommand(c.Request().Context(), cmd); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusCreated, cmd)
}

func (h *ActionsHandler) LeaseCommands(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	var req struct {
		SessionID string `json:"sessionId"`
		Limit     int32  `json:"limit"`
	}
	_ = c.Bind(&req)
	limit := req.Limit
	if limit <= 0 || limit > 25 {
		limit = 10
	}
	cmds, err := h.repo.LeasePendingCommands(c.Request().Context(), c.Param("id"), strings.TrimSpace(req.SessionID), limit, time.Now().UTC())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]any{"commands": cmds})
}

func (h *ActionsHandler) CompleteCommand(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	var req struct {
		Status string          `json:"status"`
		Result json.RawMessage `json:"result"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	status := strings.TrimSpace(req.Status)
	if status != "completed" && status != "failed" {
		return echo.NewHTTPError(http.StatusBadRequest, "status must be 'completed' or 'failed'")
	}
	ok, err := h.repo.CompleteCommand(c.Request().Context(), c.Param("commandId"), c.Param("id"), status, req.Result, time.Now().UTC())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "command not found")
	}
	return c.JSON(http.StatusOK, map[string]any{"ok": true})
}
