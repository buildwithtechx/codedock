package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

type ProjectAccessChecker interface {
	HasPermission(ctx context.Context, projectID, userID, role, permission string) bool
}

type ActionsHandler struct {
	repo          Repository
	accessChecker ProjectAccessChecker
}

func NewActionsHandler(repo Repository) *ActionsHandler {
	return &ActionsHandler{repo: repo}
}

func (h *ActionsHandler) SetAccessChecker(ac ProjectAccessChecker) {
	h.accessChecker = ac
}

func (h *ActionsHandler) authorizeProjectAccess(ctx context.Context, projectID, userID, role, boundProjectID string) error {
	if role == "admin" || role == "owner" {
		return nil
	}
	if projectID == "" {
		return echo.NewHTTPError(http.StatusForbidden, "insufficient permissions")
	}
	if role == "token" {
		if boundProjectID == "" || boundProjectID != projectID {
			return echo.NewHTTPError(http.StatusForbidden, "insufficient project permissions")
		}
		return nil
	}
	if h.accessChecker == nil || !h.accessChecker.HasPermission(ctx, projectID, userID, role, "") {
		return echo.NewHTTPError(http.StatusForbidden, "insufficient project permissions")
	}
	return nil
}

func (h *ActionsHandler) filterAccessibleWorkflows(ctx context.Context, wfs []*ActionWorkflow, userID, role, boundProjectID string) []*ActionWorkflow {
	cache := make(map[string]bool)
	filtered := make([]*ActionWorkflow, 0, len(wfs))
	for _, wf := range wfs {
		if wf == nil {
			continue
		}
		if role == "admin" || role == "owner" {
			filtered = append(filtered, wf)
			continue
		}
		if wf.ProjectID == "" {
			continue
		}
		allowed, seen := cache[wf.ProjectID]
		if !seen {
			allowed = h.authorizeProjectAccess(ctx, wf.ProjectID, userID, role, boundProjectID) == nil
			cache[wf.ProjectID] = allowed
		}
		if allowed {
			filtered = append(filtered, wf)
		}
	}
	return filtered
}

func (h *ActionsHandler) authorizeRunRead(c echo.Context, runID string) (*ActionRun, error) {
	if h.repo == nil {
		return nil, echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	userID, role, ok := utils.ExtractUser(c)
	if !ok {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}
	ctx := c.Request().Context()
	run, err := h.repo.GetRun(ctx, runID)
	if err != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if run == nil {
		return nil, echo.NewHTTPError(http.StatusNotFound, "action run not found")
	}
	if role == "admin" || role == "owner" {
		return run, nil
	}
	wf, err := h.repo.GetWorkflow(ctx, run.WorkflowID)
	if err != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	projectID := ""
	if wf != nil {
		projectID = wf.ProjectID
	}
	boundProjectID, _ := c.Get("project_id").(string)
	if err := h.authorizeProjectAccess(ctx, projectID, userID, role, boundProjectID); err != nil {
		return nil, err
	}
	return run, nil
}

func (h *ActionsHandler) requireRepo(c echo.Context) bool {
	if h.repo == nil {
		_ = echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
		return false
	}
	return true
}

func (h *ActionsHandler) authorizeWorkflowAccess(c echo.Context, workflowID string) (*ActionWorkflow, error) {
	if h.repo == nil {
		return nil, echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	userID, role, ok := utils.ExtractUser(c)
	if !ok {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}
	ctx := c.Request().Context()
	wf, err := h.repo.GetWorkflow(ctx, workflowID)
	if err != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if wf == nil {
		return nil, echo.NewHTTPError(http.StatusNotFound, "workflow not found")
	}
	boundProjectID, _ := c.Get("project_id").(string)
	if err := h.authorizeProjectAccess(ctx, wf.ProjectID, userID, role, boundProjectID); err != nil {
		return nil, err
	}
	return wf, nil
}

func (h *ActionsHandler) ListWorkflows(c echo.Context) error {
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "actions store is not initialized")
	}
	userID, role, ok := utils.ExtractUser(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}
	ctx := c.Request().Context()
	list, err := h.repo.ListWorkflows(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if role == "admin" || role == "owner" {
		return utils.Success(c, "Workflows retrieved", list)
	}
	boundProjectID, _ := c.Get("project_id").(string)
	return utils.Success(c, "Workflows retrieved", h.filterAccessibleWorkflows(ctx, list, userID, role, boundProjectID))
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
	wf, err := h.authorizeWorkflowAccess(c, c.Param("id"))
	if err != nil {
		return err
	}
	ctx := c.Request().Context()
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
	userID, role, ok := utils.ExtractUser(c)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}
	ctx := c.Request().Context()
	list, err := h.repo.ListRuns(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if role == "admin" || role == "owner" {
		return utils.Success(c, "Action runs retrieved", list)
	}
	wfs, err := h.repo.ListWorkflows(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	boundProjectID, _ := c.Get("project_id").(string)
	allowedWfs := h.filterAccessibleWorkflows(ctx, wfs, userID, role, boundProjectID)
	allowed := make(map[string]bool, len(allowedWfs))
	for _, wf := range allowedWfs {
		allowed[wf.ID] = true
	}
	filtered := make([]*ActionRun, 0, len(list))
	for _, run := range list {
		if allowed[run.WorkflowID] {
			filtered = append(filtered, run)
		}
	}
	return utils.Success(c, "Action runs retrieved", filtered)
}

func (h *ActionsHandler) GetRun(c echo.Context) error {
	run, err := h.authorizeRunRead(c, c.Param("id"))
	if err != nil {
		return err
	}
	return utils.Success(c, "Action run retrieved", run)
}

func (h *ActionsHandler) RetryRun(c echo.Context) error {
	run, err := h.authorizeRunRead(c, c.Param("id"))
	if err != nil {
		return err
	}
	ctx := c.Request().Context()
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
	existing, err := h.authorizeRunRead(c, c.Param("id"))
	if err != nil {
		return err
	}
	ctx := c.Request().Context()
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
