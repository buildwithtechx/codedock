package git

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"codedock/backend/internal/store"

	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
)

type webhookDeliveryRepo struct {
	queries *store.Queries
}

func NewWebhookDeliveryRepository(db *sql.DB) WebhookDeliveryRepository {
	return &webhookDeliveryRepo{queries: store.New(db)}
}

func nullStringFromPtr(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *s, Valid: true}
}

func ptrFromNullString(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	v := s.String
	return &v
}

func nullInt32FromPtr(i *int) sql.NullInt32 {
	if i == nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: int32(*i), Valid: true}
}

func ptrFromNullInt32(i sql.NullInt32) *int {
	if !i.Valid {
		return nil
	}
	v := int(i.Int32)
	return &v
}

func ptrTimeFromNull(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func marshalSummary(summary any) pqtype.NullRawMessage {
	if summary == nil {
		return pqtype.NullRawMessage{}
	}
	bytes, err := json.Marshal(summary)
	if err != nil {
		return pqtype.NullRawMessage{}
	}
	return pqtype.NullRawMessage{RawMessage: bytes, Valid: true}
}

func parseHandledProjectIDs(rawSummary []byte) []string {
	if len(rawSummary) == 0 {
		return nil
	}
	var parsed struct {
		HandledProjectIDs []string `json:"handledProjectIds"`
	}
	if err := json.Unmarshal(rawSummary, &parsed); err == nil {
		return parsed.HandledProjectIDs
	}
	return nil
}

func mapWebhookDelivery(row store.WebhookDelivery) WebhookDelivery {
	var summary json.RawMessage
	if row.Summary.Valid {
		summary = row.Summary.RawMessage
	}
	return WebhookDelivery{
		ID:             row.ID,
		OrganizationID: ptrFromNullString(row.OrganizationID),
		ProjectID:      ptrFromNullString(row.ProjectID),
		Source:         row.Source,
		HookID:         ptrFromNullString(row.HookID),
		DeliveryID:     ptrFromNullString(row.DeliveryID),
		Event:          row.Event,
		AuthResult:     ptrFromNullString(row.AuthResult),
		Outcome:        row.Outcome,
		ActionRef:      ptrFromNullString(row.ActionRef),
		StatusCode:     ptrFromNullInt32(row.StatusCode),
		Error:          ptrFromNullString(row.Error),
		Summary:        summary,
		ClientIP:       ptrFromNullString(row.ClientIp),
		UserAgent:      ptrFromNullString(row.UserAgent),
		DurationMs:     ptrFromNullInt32(row.DurationMs),
		ReceivedAt:     row.ReceivedAt,
		ProcessedAt:    ptrTimeFromNull(row.ProcessedAt),
	}
}

func (r *webhookDeliveryRepo) ClaimGithub(ctx context.Context, input WebhookDeliveryInput) (ClaimResult, error) {
	if input.DeliveryID == nil || *input.DeliveryID == "" {
		return ClaimResult{Claimed: true, ID: ""}, nil
	}

	claimedID, err := r.queries.ClaimGithubWebhookDelivery(ctx, store.ClaimGithubWebhookDeliveryParams{
		ID:             "wdl_" + uuid.NewString(),
		OrganizationID: nullStringFromPtr(input.OrganizationID),
		ProjectID:      nullStringFromPtr(input.ProjectID),
		HookID:         nullStringFromPtr(input.HookID),
		DeliveryID:     nullStringFromPtr(input.DeliveryID),
		Event:          input.Event,
		AuthResult:     nullStringFromPtr(input.AuthResult),
		Outcome:        "received",
		ActionRef:      nullStringFromPtr(input.ActionRef),
		StatusCode:     nullInt32FromPtr(input.StatusCode),
		Error:          nullStringFromPtr(input.Error),
		Summary:        marshalSummary(input.Summary),
		ClientIp:       nullStringFromPtr(input.ClientIP),
		UserAgent:      nullStringFromPtr(input.UserAgent),
		DurationMs:     nullInt32FromPtr(input.DurationMs),
	})
	if err == nil && claimedID != "" {
		return ClaimResult{Claimed: true, ID: claimedID}, nil
	}
	if err != nil && err != sql.ErrNoRows {
		return ClaimResult{Claimed: false}, fmt.Errorf("failed to claim github delivery: %w", err)
	}

	// Conflict occurred. Check if this is an operator retry of a finished failure.
	retried, err := r.queries.RetryFailedGithubWebhookDelivery(ctx, store.RetryFailedGithubWebhookDeliveryParams{
		DeliveryID: nullStringFromPtr(input.DeliveryID),
		Event:      input.Event,
	})
	if err == nil && retried.ID != "" {
		return ClaimResult{
			Claimed:           true,
			ID:                retried.ID,
			HandledProjectIDs: parseHandledProjectIDs(retried.Summary.RawMessage),
		}, nil
	}
	return ClaimResult{Claimed: false}, nil
}

func (r *webhookDeliveryRepo) Record(ctx context.Context, input WebhookDeliveryInput) (string, error) {
	return r.queries.RecordWebhookDelivery(ctx, store.RecordWebhookDeliveryParams{
		ID:             "wdl_" + uuid.NewString(),
		OrganizationID: nullStringFromPtr(input.OrganizationID),
		ProjectID:      nullStringFromPtr(input.ProjectID),
		Source:         input.Source,
		HookID:         nullStringFromPtr(input.HookID),
		DeliveryID:     nullStringFromPtr(input.DeliveryID),
		Event:          input.Event,
		AuthResult:     nullStringFromPtr(input.AuthResult),
		Outcome:        input.Outcome,
		ActionRef:      nullStringFromPtr(input.ActionRef),
		StatusCode:     nullInt32FromPtr(input.StatusCode),
		Error:          nullStringFromPtr(input.Error),
		Summary:        marshalSummary(input.Summary),
		ClientIp:       nullStringFromPtr(input.ClientIP),
		UserAgent:      nullStringFromPtr(input.UserAgent),
		DurationMs:     nullInt32FromPtr(input.DurationMs),
	})
}

func (r *webhookDeliveryRepo) MarkProcessed(ctx context.Context, id string, res WebhookDeliveryResult) error {
	if id == "" {
		return nil
	}
	return r.queries.MarkWebhookDeliveryProcessed(ctx, store.MarkWebhookDeliveryProcessedParams{
		Outcome:    res.Outcome,
		ActionRef:  nullStringFromPtr(res.ActionRef),
		StatusCode: nullInt32FromPtr(res.StatusCode),
		Error:      nullStringFromPtr(res.Error),
		Summary:    marshalSummary(res.Summary),
		DurationMs: nullInt32FromPtr(res.DurationMs),
		ID:         id,
	})
}

func (r *webhookDeliveryRepo) ListByProject(ctx context.Context, projectID string, limit int, cursor string) ([]WebhookDelivery, string, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var (
		rows []store.WebhookDelivery
		err  error
	)
	projID := sql.NullString{String: projectID, Valid: true}
	if cursor != "" {
		cursorTime, parseErr := time.Parse(time.RFC3339Nano, cursor)
		if parseErr != nil {
			cursorTime, parseErr = time.Parse(time.RFC3339, cursor)
			if parseErr != nil {
				return nil, "", fmt.Errorf("invalid webhook cursor: %w", parseErr)
			}
		}
		rows, err = r.queries.ListWebhookDeliveriesByProjectBefore(ctx, store.ListWebhookDeliveriesByProjectBeforeParams{
			ProjectID:  projID,
			ReceivedAt: cursorTime,
			Limit:      int32(limit + 1),
		})
	} else {
		rows, err = r.queries.ListWebhookDeliveriesByProject(ctx, store.ListWebhookDeliveriesByProjectParams{
			ProjectID: projID,
			Limit:     int32(limit + 1),
		})
	}
	if err != nil {
		return nil, "", fmt.Errorf("failed to query webhook deliveries: %w", err)
	}

	deliveries := make([]WebhookDelivery, 0, len(rows))
	for _, row := range rows {
		deliveries = append(deliveries, mapWebhookDelivery(row))
	}

	nextCursor := ""
	if len(deliveries) > limit {
		nextCursor = deliveries[limit-1].ReceivedAt.Format(time.RFC3339Nano)
		deliveries = deliveries[:limit]
	}
	return deliveries, nextCursor, nil
}

func (r *webhookDeliveryRepo) Prune(ctx context.Context, olderThan time.Duration) (int64, error) {
	return r.queries.PruneWebhookDeliveries(ctx, time.Now().Add(-olderThan))
}
