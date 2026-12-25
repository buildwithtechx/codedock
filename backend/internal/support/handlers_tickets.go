package support

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

func (h *SupportHandler) CreateTicket(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "support store is not initialized")
	}
	var input CloudSupportCustomerInput
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}
	subject := strings.TrimSpace(input.Subject)
	message := strings.TrimSpace(input.Message)
	if subject == "" || message == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Subject and message are required")
	}
	category := input.Category
	if category == "" {
		category = CloudSupportCategoryGeneral
	}
	ctx := c.Request().Context()
	_, email := utils.ExtractClaims(c)
	if blocked, err := h.repo.IsBlocked(ctx, email, c.RealIP()); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	} else if blocked {
		return echo.NewHTTPError(http.StatusForbidden, "Support intake is blocked for this account or IP")
	}
	now := time.Now().UTC()
	record := &CloudSupportTicketRecord{
		ID:        generateSupportID(),
		AccountID: userID,
		Subject:   subject,
		Category:  category,
		Status:    CloudSupportStatusOpen,
		Message:   message,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := h.repo.CreateTicket(ctx, record); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusCreated, CloudSupportReceipt{ID: record.ID, CreatedAt: now.Format(time.RFC3339)})
}

func (h *SupportHandler) GetTicket(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "support store is not initialized")
	}
	record, msgs, err := h.repo.GetTicket(c.Request().Context(), c.Param("id"), userID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if record == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Ticket not found")
	}
	return c.JSON(http.StatusOK, buildTicketDetail(record, msgs))
}

func (h *SupportHandler) ReplyTicket(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "support store is not initialized")
	}
	var input CloudSupportCustomerReply
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}
	body := strings.TrimSpace(input.Message)
	if body == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Message is required")
	}
	ctx := c.Request().Context()
	id := c.Param("id")
	record, _, err := h.repo.GetTicket(ctx, id, userID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if record == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Ticket not found")
	}
	now := time.Now().UTC()
	msg := &CloudSupportMessageRecord{
		ID:        generateMessageID(),
		TicketID:  id,
		Author:    CloudSupportAuthorCustomer,
		Body:      body,
		CreatedAt: now,
	}
	if err := h.repo.AddMessage(ctx, msg, now); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	record, msgs, err := h.repo.GetTicket(ctx, id, userID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusCreated, buildTicketDetail(record, msgs))
}
