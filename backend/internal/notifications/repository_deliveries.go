package notifications

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
)

type NotificationDeliveryRepo struct {
	queries *store.Queries
}

func NewNotificationDeliveryRepo(db *sql.DB) *NotificationDeliveryRepo {
	return &NotificationDeliveryRepo{queries: store.New(db)}
}

func (r *NotificationDeliveryRepo) RecordDelivery(ctx context.Context, delivery *NotificationDelivery) error {
	if delivery.ID == "" {
		delivery.ID = uuid.NewString()
	}
	err := r.queries.RecordNotificationDelivery(ctx, store.RecordNotificationDeliveryParams{
		ID:        delivery.ID,
		EventType: delivery.EventType,
		Channel:   delivery.Channel,
		Title:     delivery.Title,
		Success:   delivery.Success,
		Error:     delivery.Error,
	})
	if err != nil {
		return fmt.Errorf("failed to record notification delivery: %w", err)
	}
	return nil
}

func (r *NotificationDeliveryRepo) ListDeliveries(ctx context.Context, limit int) ([]NotificationDelivery, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	rows, err := r.queries.ListNotificationDeliveries(ctx, int32(limit))
	if err != nil {
		return nil, fmt.Errorf("failed to list notification deliveries: %w", err)
	}
	deliveries := make([]NotificationDelivery, 0, len(rows))
	for _, row := range rows {
		deliveries = append(deliveries, NotificationDelivery{
			ID:        row.ID,
			EventType: row.EventType,
			Channel:   row.Channel,
			Title:     row.Title,
			Success:   row.Success,
			Error:     row.Error,
			CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339Nano),
		})
	}
	return deliveries, nil
}
