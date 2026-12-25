package notifications

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
)

type DeviceTokenRepo struct {
	queries *store.Queries
}

func NewDeviceTokenRepo(db *sql.DB) *DeviceTokenRepo {
	return &DeviceTokenRepo{queries: store.New(db)}
}

func mapDeviceToken(row store.NotificationDeviceToken) *DeviceToken {
	return &DeviceToken{
		ID:        row.ID,
		UserID:    row.UserID,
		Token:     row.Token,
		Platform:  row.Platform,
		CreatedAt: row.CreatedAt,
	}
}

func (r *DeviceTokenRepo) RegisterToken(ctx context.Context, userID, token, platform string) (*DeviceToken, error) {
	if token == "" {
		return nil, fmt.Errorf("device token is required")
	}
	if platform == "" {
		platform = "expo"
	}
	row, err := r.queries.UpsertNotificationDeviceToken(ctx, store.UpsertNotificationDeviceTokenParams{
		ID:        uuid.NewString(),
		UserID:    userID,
		Token:     token,
		Platform:  platform,
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		return nil, fmt.Errorf("register device token: %w", err)
	}
	return mapDeviceToken(row), nil
}

func (r *DeviceTokenRepo) DeleteToken(ctx context.Context, userID, token string) error {
	err := r.queries.DeleteNotificationDeviceToken(ctx, store.DeleteNotificationDeviceTokenParams{
		Token:   token,
		Column2: userID,
	})
	if err != nil {
		return fmt.Errorf("delete device token: %w", err)
	}
	return nil
}

func (r *DeviceTokenRepo) ListTokensByUser(ctx context.Context, userID string) ([]*DeviceToken, error) {
	rows, err := r.queries.ListNotificationDeviceTokensByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list device tokens by user: %w", err)
	}
	tokens := make([]*DeviceToken, 0, len(rows))
	for _, row := range rows {
		tokens = append(tokens, mapDeviceToken(row))
	}
	return tokens, nil
}

func (r *DeviceTokenRepo) ListAllTokens(ctx context.Context) ([]*DeviceToken, error) {
	rows, err := r.queries.ListAllNotificationDeviceTokens(ctx)
	if err != nil {
		return nil, fmt.Errorf("list all device tokens: %w", err)
	}
	tokens := make([]*DeviceToken, 0, len(rows))
	for _, row := range rows {
		tokens = append(tokens, mapDeviceToken(row))
	}
	return tokens, nil
}
