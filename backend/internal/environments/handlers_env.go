package environments

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

type ProjectPermissionChecker interface {
	HasPermission(ctx context.Context, projectID, userID, role, permission string) bool
}

type EnvironmentHandler struct {
	envService    *EnvironmentService
	permChecker   ProjectPermissionChecker
	suggestionSvc *EnvSuggestionService
}

func NewEnvironmentHandler(s *EnvironmentService, pc ProjectPermissionChecker, ss *EnvSuggestionService) *EnvironmentHandler {
	return &EnvironmentHandler{
		envService:    s,
		permChecker:   pc,
		suggestionSvc: ss,
	}
}

func (h *EnvironmentHandler) hasAccess(ctx echo.Context, projectID string, permission ...string) bool {
	userID, role, ok := utils.ExtractUser(ctx)
	if !ok {
		return false
	}
	if role == "admin" || role == "owner" {
		return true
	}
	if projectID == "" || h.permChecker == nil {
		return false
	}
	perm := "admin"
	if len(permission) > 0 {
		perm = permission[0]
	}
	return h.permChecker.HasPermission(ctx.Request().Context(), projectID, userID, role, perm)
}

func (h *EnvironmentHandler) ListByProject(c echo.Context) error {
	projectID := c.Param("id")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing project id parameter")
	}
	if !h.hasAccess(c, projectID, "") {
		return utils.Error(c, http.StatusForbidden, "insufficient permissions")
	}
	envs, err := h.envService.ListByProject(c.Request().Context(), projectID)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Operation successful", envs)
}

func (h *EnvironmentHandler) Create(c echo.Context) error {
	projectID := c.Param("id")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing project id parameter")
	}
	if !h.hasAccess(c, projectID, "admin") {
		return utils.Error(c, http.StatusForbidden, "insufficient permissions")
	}
	var env EnvironmentConfig
	if err := c.Bind(&env); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid payload")
	}
	env.ProjectID = projectID
	if env.Name == "" {
		return utils.Error(c, http.StatusBadRequest, "environment name is required")
	}
	created, err := h.envService.CreateEnvironment(c.Request().Context(), &env)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return utils.Created(c, "Created successfully", created)
}

func (h *EnvironmentHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return utils.Error(c, http.StatusBadRequest, "missing id parameter")
	}

	env, err := h.envService.GetEnvironment(c.Request().Context(), id)
	if err != nil || env == nil {
		return utils.Error(c, http.StatusNotFound, "environment not found")
	}
	if !h.hasAccess(c, env.ProjectID) {
		return utils.Error(c, http.StatusForbidden, "insufficient permissions")
	}

	if err := h.envService.DeleteEnvironment(c.Request().Context(), id); err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *EnvironmentHandler) GetVars(c echo.Context) error {
	projectID := c.Param("id")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing project id parameter")
	}
	if !h.hasAccess(c, projectID, "") {
		return utils.Error(c, http.StatusForbidden, "insufficient permissions")
	}
	vars, err := h.envService.GetVars(c.Request().Context(), projectID)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	if vars == nil {
		vars = map[string]string{}
	}
	return utils.Success(c, "Operation successful", vars)
}

func parseProjectEnvPayload(raw map[string]any) (map[string]string, map[string]bool, error) {
	vars := make(map[string]string)
	secrets := make(map[string]bool)

	if nested, ok := raw["variables"].(map[string]any); ok {
		for k, v := range nested {
			key := strings.TrimSpace(k)
			if key == "" {
				return nil, nil, fmt.Errorf("variable key cannot be empty")
			}
			vars[key] = fmt.Sprint(v)
			if utils.IsSensitiveEnvKey(key) {
				secrets[key] = true
			}
		}
		return vars, secrets, nil
	}

	// Single flat variable payload: {"key": "FOO", "value": "bar", "isSecret": true, "environmentId": "..."}
	if _, hasKey := raw["key"]; hasKey {
		key := strings.TrimSpace(fmt.Sprint(raw["key"]))
		if key == "" {
			return nil, nil, fmt.Errorf("variable key is required")
		}
		val := ""
		if v, hasVal := raw["value"]; hasVal && v != nil {
			val = fmt.Sprint(v)
		}
		isSecret := utils.IsSensitiveEnvKey(key)
		if b, ok := raw["isSecret"].(bool); ok && b {
			isSecret = true
		}
		vars[key] = val
		if isSecret {
			secrets[key] = true
		}
		return vars, secrets, nil
	}

	// Guard against accidental metadata-only flat objects being stored as env vars.
	reserved := map[string]bool{"value": true, "isSecret": true, "environmentId": true, "target": true}
	for k, v := range raw {
		if reserved[k] {
			return nil, nil, fmt.Errorf("unexpected field %q; send {\"variables\": {...}} or {\"key\": ..., \"value\": ...}", k)
		}
		key := strings.TrimSpace(k)
		if key == "" {
			return nil, nil, fmt.Errorf("variable key cannot be empty")
		}
		vars[key] = fmt.Sprint(v)
		if utils.IsSensitiveEnvKey(key) {
			secrets[key] = true
		}
	}
	return vars, secrets, nil
}

func (h *EnvironmentHandler) SetVars(c echo.Context) error {
	projectID := c.Param("id")
	if projectID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing project id parameter")
	}
	if !h.hasAccess(c, projectID, "admin") {
		return utils.Error(c, http.StatusForbidden, "insufficient permissions")
	}
	var raw map[string]any
	if err := c.Bind(&raw); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid payload")
	}
	vars, secrets, err := parseProjectEnvPayload(raw)
	if err != nil {
		return utils.Error(c, http.StatusBadRequest, err.Error())
	}
	if len(vars) == 0 {
		return utils.Error(c, http.StatusBadRequest, "at least one environment variable is required")
	}
	resp := make(map[string]string, len(vars))
	for k, v := range vars {
		if err := h.envService.SetVar(c.Request().Context(), projectID, k, v); err != nil {
			return utils.Error(c, http.StatusInternalServerError, err.Error())
		}
		if secrets[k] {
			resp[k] = "********"
		} else {
			resp[k] = v
		}
	}
	return utils.Success(c, "Operation successful", resp)
}

func (h *EnvironmentHandler) SuggestVars(c echo.Context) error {
	if h.suggestionSvc == nil {
		return utils.Success(c, "Operation successful", []EnvExampleVariableSuggestion{})
	}
	repoURL := c.QueryParam("repoUrl")
	branch := c.QueryParam("branch")
	rootDir := c.QueryParam("rootDir")
	if repoURL == "" {
		return utils.Error(c, http.StatusBadRequest, "repoUrl parameter required")
	}
	suggestions, err := h.suggestionSvc.SuggestEnvVars(c.Request().Context(), repoURL, branch, rootDir)
	if err != nil {
		return utils.Error(c, http.StatusBadRequest, err.Error())
	}
	return utils.Success(c, "Operation successful", suggestions)
}
