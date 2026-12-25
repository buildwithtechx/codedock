package support

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/utils"
)

type SupportHandler struct {
	repo Repository
}

func NewSupportHandler(repo Repository) *SupportHandler {
	return &SupportHandler{repo: repo}
}

func generateSupportID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return fmt.Sprintf("SUP-%s", strings.ToUpper(hex.EncodeToString(b)))
}

func generateMessageID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("msg-%s", hex.EncodeToString(b))
}

func buildTicketDetail(record *CloudSupportTicketRecord, msgs []*CloudSupportMessageRecord) CloudSupportCustomerDetail {
	items := make([]CloudSupportCustomerMessageItem, 0, len(msgs))
	for _, m := range msgs {
		items = append(items, CloudSupportCustomerMessageItem{
			ID:        m.ID,
			Author:    m.Author,
			Body:      m.Body,
			CreatedAt: m.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return CloudSupportCustomerDetail{
		Ticket: CloudSupportCustomerTicketDetail{
			CloudSupportCustomerTicket: CloudSupportCustomerTicket{
				ID:        record.ID,
				Subject:   record.Subject,
				Category:  record.Category,
				Status:    record.Status,
				CreatedAt: record.CreatedAt.UTC().Format(time.RFC3339),
				UpdatedAt: record.UpdatedAt.UTC().Format(time.RFC3339),
			},
			Message: record.Message,
		},
		Messages: items,
	}
}

func (h *SupportHandler) GetSession(c echo.Context) error {
	userID, email := utils.ExtractClaims(c)
	if userID == "" {
		return c.JSON(http.StatusOK, CloudSupportSession{Account: nil})
	}
	name := email
	if parts := strings.Split(email, "@"); len(parts) > 0 {
		name = parts[0]
	}
	return c.JSON(http.StatusOK, CloudSupportSession{
		Account: &CloudSupportAccountInfo{
			Key:   userID,
			ID:    userID,
			Name:  &name,
			Email: email,
		},
	})
}

func (h *SupportHandler) ListTickets(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "support store is not initialized")
	}
	statusFilter := CloudSupportStatus(strings.TrimSpace(c.QueryParam("status")))
	search := strings.TrimSpace(c.QueryParam("search"))
	limit := 25
	if limitStr := c.QueryParam("limit"); limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil && parsed > 0 && parsed <= 50 {
			limit = parsed
		}
	}
	before := strings.TrimSpace(c.QueryParam("before"))
	rows, err := h.repo.ListTickets(c.Request().Context(), userID, statusFilter, search, limit+1, before)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	var nextCursor *string
	if len(rows) > limit {
		cursor := rows[limit-1].ID
		nextCursor = &cursor
		rows = rows[:limit]
	}
	results := make([]CloudSupportCustomerTicket, 0, len(rows))
	for _, t := range rows {
		results = append(results, CloudSupportCustomerTicket{
			ID:        t.ID,
			Subject:   t.Subject,
			Category:  t.Category,
			Status:    t.Status,
			CreatedAt: t.CreatedAt.UTC().Format(time.RFC3339),
			UpdatedAt: t.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}
	return c.JSON(http.StatusOK, CloudSupportCustomerList{Tickets: results, NextCursor: nextCursor})
}

func (h *SupportHandler) UpdateStatus(c echo.Context) error {
	userID := utils.ExtractUserID(c)
	if userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "Authentication required")
	}
	if h.repo == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "support store is not initialized")
	}
	var input CloudSupportCustomerStatus
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}
	if input.Status != CloudSupportStatusOpen && input.Status != CloudSupportStatusResolved {
		return echo.NewHTTPError(http.StatusBadRequest, "Status must be 'open' or 'resolved'")
	}
	record, msgs, err := h.repo.UpdateStatus(c.Request().Context(), c.Param("id"), userID, input.Status, time.Now().UTC())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if record == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Ticket not found")
	}
	return c.JSON(http.StatusOK, buildTicketDetail(record, msgs))
}
