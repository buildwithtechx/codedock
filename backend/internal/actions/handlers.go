package actions

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

type ActionsHandler struct {
	repo Repository
}

func NewActionsHandler(repo Repository) *ActionsHandler {
	return &ActionsHandler{repo: repo}
}

func (h *ActionsHandler) requireRepo(c echo.Context) bool {
	if h.repo == nil {
		_ = echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
		return false
	}
	return true
}

func (h *ActionsHandler) ListWorkflows(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	list, err := h.repo.ListWorkflows(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Workflows retrieved", list)
}

func (h *ActionsHandler) CreateWorkflow(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	var req CreateWorkflowRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid create workflow payload")
	}
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "workflow name is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	wf := &ActionWorkflow{
		ID:          "wf-" + hex.EncodeToString(generateActionBytes(6)),
		ProjectID:   req.ProjectID,
		Name:        req.Name,
		Description: req.Description,
		Trigger:     req.Trigger,
		YAML:        req.YAML,
		Enabled:     true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if wf.Trigger == "" {
		wf.Trigger = "push"
	}
	if err := h.repo.CreateWorkflow(c.Request().Context(), wf); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Workflow created", wf)
}

func (h *ActionsHandler) DispatchWorkflow(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	ctx := c.Request().Context()
	wf, err := h.repo.GetWorkflow(ctx, c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if wf == nil {
		return echo.NewHTTPError(http.StatusNotFound, "workflow not found")
	}
	num, err := h.repo.NextRunNumber(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	now := time.Now().UTC().Format(time.RFC3339)
	newRun := &ActionRun{
		ID:          "run-" + hex.EncodeToString(generateActionBytes(6)),
		WorkflowID:  wf.ID,
		Name:        wf.Name,
		Number:      num,
		Status:      "running",
		TriggeredBy: "manual",
		Logs:        "[Dispatch] Workflow triggered manually\n[Worker] Queued for runner\n",
		StartedAt:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := h.repo.CreateRun(ctx, newRun); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Workflow dispatched", newRun)
}

func (h *ActionsHandler) ListRuns(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	list, err := h.repo.ListRuns(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Action runs retrieved", list)
}

func (h *ActionsHandler) GetRun(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	run, err := h.repo.GetRun(c.Request().Context(), c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if run == nil {
		return echo.NewHTTPError(http.StatusNotFound, "action run not found")
	}
	return utils.Success(c, "Action run retrieved", run)
}

func (h *ActionsHandler) RetryRun(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	ctx := c.Request().Context()
	run, err := h.repo.GetRun(ctx, c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if run == nil {
		return echo.NewHTTPError(http.StatusNotFound, "action run not found")
	}
	num, err := h.repo.NextRunNumber(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	now := time.Now().UTC().Format(time.RFC3339)
	newRun := &ActionRun{
		ID:          "run-" + hex.EncodeToString(generateActionBytes(6)),
		WorkflowID:  run.WorkflowID,
		Name:        run.Name,
		Number:      num,
		Status:      "running",
		TriggeredBy: "retry",
		RunnerID:    run.RunnerID,
		Logs:        "[Retry] Re-dispatching workflow job\n[Worker] Queued for runner\n",
		StartedAt:   now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := h.repo.CreateRun(ctx, newRun); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Action run retried", newRun)
}

func (h *ActionsHandler) CancelRun(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	ctx := c.Request().Context()
	existing, err := h.repo.GetRun(ctx, c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if existing == nil {
		return echo.NewHTTPError(http.StatusNotFound, "action run not found")
	}
	run, err := h.repo.CancelRun(ctx, existing.ID, time.Now().UTC().Format(time.RFC3339), "\n[Abort] Run cancelled by operator")
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Action run cancelled", run)
}

func (h *ActionsHandler) DeleteWorkflow(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	id := c.Param("id")
	deleted, err := h.repo.DeleteWorkflow(c.Request().Context(), id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if !deleted {
		return echo.NewHTTPError(http.StatusNotFound, "workflow not found")
	}
	return utils.Success(c, "Workflow deleted", map[string]string{"id": id})
}

func (h *ActionsHandler) DeleteRun(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	id := c.Param("id")
	deleted, err := h.repo.DeleteRun(c.Request().Context(), id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if !deleted {
		return echo.NewHTTPError(http.StatusNotFound, "action run not found")
	}
	return utils.Success(c, "Action run deleted", map[string]string{"id": id})
}

func generateActionBytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}
