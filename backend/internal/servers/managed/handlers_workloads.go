package managed

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

// WorkloadsHandler serves SSH-backed managed systemd workload endpoints.
type WorkloadsHandler struct {
	svc *WorkloadsService
}

func NewWorkloadsHandler(svc *WorkloadsService) *WorkloadsHandler {
	return &WorkloadsHandler{svc: svc}
}

func mapWorkloadErr(c echo.Context, err error) error {
	switch {
	case errors.Is(err, ErrServerNotFound), errors.Is(err, ErrWorkloadNotFound):
		return utils.Error(c, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrWorkloadNotAllowed):
		return utils.Error(c, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrWorkloadLimit):
		return utils.Error(c, http.StatusConflict, err.Error())
	default:
		return utils.Error(c, http.StatusBadRequest, err.Error())
	}
}

func (h *WorkloadsHandler) ListWorkloads(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	if h == nil || h.svc == nil {
		return utils.Error(c, http.StatusServiceUnavailable, "managed workloads service is not configured")
	}
	list, truncated, err := h.svc.List(c.Request().Context(), c.Param("id"), userID)
	if err != nil {
		return mapWorkloadErr(c, err)
	}
	return utils.Success(c, "Managed workloads retrieved", map[string]any{
		"workloads": list,
		"truncated": truncated,
	})
}

func (h *WorkloadsHandler) CreateWorkload(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	if h == nil || h.svc == nil {
		return utils.Error(c, http.StatusServiceUnavailable, "managed workloads service is not configured")
	}
	var req CreateWorkloadInput
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid request payload")
	}
	workload, err := h.svc.Create(c.Request().Context(), c.Param("id"), userID, req)
	if err != nil {
		return mapWorkloadErr(c, err)
	}
	return utils.Success(c, "Managed workload created", workload)
}

func (h *WorkloadsHandler) ControlWorkload(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	if h == nil || h.svc == nil {
		return utils.Error(c, http.StatusServiceUnavailable, "managed workloads service is not configured")
	}
	var req struct {
		WorkloadID string `json:"workloadId"`
		Action     string `json:"action"`
		Confirm    bool   `json:"confirm"`
	}
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid request payload")
	}
	if strings.TrimSpace(req.WorkloadID) == "" {
		return utils.Error(c, http.StatusBadRequest, "workloadId is required")
	}
	workload, err := h.svc.Control(c.Request().Context(), c.Param("id"), userID, req.WorkloadID, req.Action, req.Confirm)
	if err != nil {
		return mapWorkloadErr(c, err)
	}
	return utils.Success(c, "Managed workload updated", map[string]any{
		"ok":       true,
		"workload": workload,
	})
}

func (h *WorkloadsHandler) WorkloadLogs(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return utils.Error(c, http.StatusUnauthorized, "unauthorized")
	}
	if h == nil || h.svc == nil {
		return utils.Error(c, http.StatusServiceUnavailable, "managed workloads service is not configured")
	}
	var req struct {
		WorkloadID string `json:"workloadId"`
		Tail       int    `json:"tail"`
	}
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid request payload")
	}
	if strings.TrimSpace(req.WorkloadID) == "" {
		return utils.Error(c, http.StatusBadRequest, "workloadId is required")
	}
	logs, truncated, err := h.svc.Logs(c.Request().Context(), c.Param("id"), userID, req.WorkloadID, req.Tail)
	if err != nil {
		return mapWorkloadErr(c, err)
	}
	return utils.Success(c, "Managed workload logs retrieved", map[string]any{
		"logs":      logs,
		"truncated": truncated,
	})
}
