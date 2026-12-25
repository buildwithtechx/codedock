package vars

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

type ServiceInterface interface {
	CreateVariable(ctx context.Context, v *Variable) (*Variable, error)
	UpdateVariable(ctx context.Context, v *Variable) error
	GetVariable(ctx context.Context, id string) (*Variable, error)
	ListVariablesByService(ctx context.Context, serviceID string) ([]*Variable, error)
	DeleteVariable(ctx context.Context, id string) error
}

type AccessChecker interface {
	HasPermission(ctx context.Context, projectID, userID, role, permission string) bool
	AccessibleServiceIDs(ctx context.Context, userID, role string) (map[string]bool, error)
}

type VariableHandler struct {
	service ServiceInterface
	access  AccessChecker
}

func NewVariableHandler(s ServiceInterface, ac AccessChecker) *VariableHandler {
	return &VariableHandler{service: s, access: ac}
}

type serviceProjectResolver interface {
	GetServiceProjectID(ctx context.Context, serviceID string) (string, error)
}

func (h *VariableHandler) authorizeService(c echo.Context, serviceID string, adminOnly bool) bool {
	userID, role, ok := utils.ExtractUser(c)
	if !ok {
		_ = utils.Error(c, http.StatusUnauthorized, "unauthorized")
		return false
	}
	if role == "admin" || role == "owner" {
		return true
	}
	if h.access == nil {
		_ = utils.Error(c, http.StatusForbidden, "insufficient permissions")
		return false
	}
	if resolver, ok := h.service.(serviceProjectResolver); ok {
		projectID, err := resolver.GetServiceProjectID(c.Request().Context(), serviceID)
		if err != nil || projectID == "" {
			_ = utils.Error(c, http.StatusNotFound, "service not found")
			return false
		}
		perm := ""
		if adminOnly {
			perm = "admin"
		}
		if !h.access.HasPermission(c.Request().Context(), projectID, userID, role, perm) {
			_ = utils.Error(c, http.StatusForbidden, "insufficient permissions")
			return false
		}
		return true
	}
	allowed, err := h.access.AccessibleServiceIDs(c.Request().Context(), userID, role)
	if err != nil || !allowed[serviceID] {
		_ = utils.Error(c, http.StatusForbidden, "insufficient permissions")
		return false
	}
	return true
}

func (h *VariableHandler) List(c echo.Context) error {
	serviceID := c.Param("serviceId")
	if serviceID == "" {
		serviceID = c.Param("id")
	}
	if serviceID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing service id")
	}
	if !h.authorizeService(c, serviceID, false) {
		return nil
	}

	vars, err := h.service.ListVariablesByService(c.Request().Context(), serviceID)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Operation successful", vars)
}

func (h *VariableHandler) Create(c echo.Context) error {
	serviceID := c.Param("serviceId")
	if serviceID == "" {
		serviceID = c.Param("id")
	}
	if serviceID == "" {
		return utils.Error(c, http.StatusBadRequest, "missing service id")
	}
	if !h.authorizeService(c, serviceID, true) {
		return nil
	}

	var req CreateVariableRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid payload")
	}
	if req.Key == "" {
		return utils.Error(c, http.StatusBadRequest, "key is required")
	}

	v := &Variable{
		ServiceID: serviceID,
		Key:       req.Key,
		Value:     req.Value,
		IsSecret:  req.IsSecret,
	}
	created, err := h.service.CreateVariable(c.Request().Context(), v)
	if err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return utils.Created(c, "Created successfully", created)
}

func (h *VariableHandler) Update(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		id = c.Param("varId")
	}
	if id == "" {
		return utils.Error(c, http.StatusBadRequest, "missing variable id")
	}

	serviceID := c.Param("serviceId")
	existing, err := h.service.GetVariable(c.Request().Context(), id)
	if err != nil || existing == nil {
		return utils.Error(c, http.StatusNotFound, "variable not found")
	}
	if serviceID != "" && existing.ServiceID != serviceID {
		return utils.Error(c, http.StatusBadRequest, "mismatched service id")
	}
	if !h.authorizeService(c, existing.ServiceID, true) {
		return nil
	}

	var req UpdateVariableRequest
	if err := c.Bind(&req); err != nil {
		return utils.Error(c, http.StatusBadRequest, "invalid payload")
	}
	if req.Key != nil && *req.Key != "" {
		existing.Key = *req.Key
	}
	if req.Value != nil {
		existing.Value = *req.Value
	}
	if req.IsSecret != nil {
		existing.IsSecret = *req.IsSecret
	}

	if err := h.service.UpdateVariable(c.Request().Context(), existing); err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return utils.Success(c, "Updated successfully", existing)
}

func (h *VariableHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		id = c.Param("varId")
	}
	if id == "" {
		return utils.Error(c, http.StatusBadRequest, "missing variable id")
	}

	serviceID := c.Param("serviceId")
	existing, err := h.service.GetVariable(c.Request().Context(), id)
	if err != nil || existing == nil {
		return utils.Error(c, http.StatusNotFound, "variable not found")
	}
	if serviceID != "" && existing.ServiceID != serviceID {
		return utils.Error(c, http.StatusBadRequest, "mismatched service id")
	}
	if !h.authorizeService(c, existing.ServiceID, true) {
		return nil
	}

	if err := h.service.DeleteVariable(c.Request().Context(), id); err != nil {
		return utils.Error(c, http.StatusInternalServerError, err.Error())
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *VariableHandler) Suggest(c echo.Context) error {
	serviceID := c.Param("serviceId")
	if serviceID == "" {
		serviceID = c.Param("id")
	}
	if serviceID != "" {
		if !h.authorizeService(c, serviceID, false) {
			return nil
		}
	}
	return utils.Success(c, "Suggestions", []any{})
}
