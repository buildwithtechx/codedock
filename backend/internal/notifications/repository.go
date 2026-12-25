package notifications

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
)

type NotificationSettingsRepo struct {
	queries *store.Queries
	mu      sync.Mutex
}

func NewNotificationSettingsRepo(db *sql.DB) *NotificationSettingsRepo {
	return &NotificationSettingsRepo{queries: store.New(db)}
}

func parseTimeOrNow(s string, fallback time.Time) time.Time {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t
	}
	return fallback
}

func settingsToCreateParams(cfg *NotificationSettings, now time.Time) store.CreateNotificationSettingsParams {
	return store.CreateNotificationSettingsParams{
		ID: cfg.ID, DiscordWebhookUrl: cfg.DiscordWebhookURL, DiscordPingEnabled: cfg.DiscordPingEnabled,
		DiscordEnabled: cfg.DiscordEnabled, SlackWebhookUrl: cfg.SlackWebhookURL, SlackEnabled: cfg.SlackEnabled,
		TelegramBotToken: cfg.TelegramBotToken, TelegramChatID: cfg.TelegramChatID, TelegramEnabled: cfg.TelegramEnabled,
		SmtpHost: cfg.SMTPHost, SmtpPort: int32(cfg.SMTPPort), SmtpUser: cfg.SMTPUser,
		SmtpPassword: cfg.SMTPPassword, SmtpFromName: cfg.SMTPFromName, SmtpFromAddress: cfg.SMTPFromAddress,
		SmtpEnabled: cfg.SMTPEnabled, ResendApiKey: cfg.ResendAPIKey, ResendEnabled: cfg.ResendEnabled,
		PushoverUserKey: cfg.PushoverUserKey, PushoverApiToken: cfg.PushoverAPIToken, PushoverEnabled: cfg.PushoverEnabled,
		GenericWebhookUrl: cfg.GenericWebhookURL, GenericWebhookEnabled: cfg.GenericWebhookEnabled,
		ExpoPushToken: cfg.ExpoPushToken, ExpoEnabled: cfg.ExpoEnabled, NotificationAlerts: cfg.NotificationAlerts,
		CreatedAt: parseTimeOrNow(cfg.CreatedAt, now), UpdatedAt: parseTimeOrNow(cfg.UpdatedAt, now),
	}
}

func mapNotificationSettings(row store.GetGlobalNotificationSettingsRow) *NotificationSettings {
	return &NotificationSettings{
		ID: row.ID, DiscordWebhookURL: row.DiscordWebhookUrl, DiscordPingEnabled: row.DiscordPingEnabled,
		DiscordEnabled: row.DiscordEnabled, SlackWebhookURL: row.SlackWebhookUrl, SlackEnabled: row.SlackEnabled,
		TelegramBotToken: row.TelegramBotToken, TelegramChatID: row.TelegramChatID, TelegramEnabled: row.TelegramEnabled,
		SMTPHost: row.SmtpHost, SMTPPort: int(row.SmtpPort), SMTPUser: row.SmtpUser,
		SMTPPassword: row.SmtpPassword, SMTPFromName: row.SmtpFromName, SMTPFromAddress: row.SmtpFromAddress,
		SMTPEnabled: row.SmtpEnabled, ResendAPIKey: row.ResendApiKey, ResendEnabled: row.ResendEnabled,
		PushoverUserKey: row.PushoverUserKey, PushoverAPIToken: row.PushoverApiToken, PushoverEnabled: row.PushoverEnabled,
		GenericWebhookURL: row.GenericWebhookUrl, GenericWebhookEnabled: row.GenericWebhookEnabled,
		ExpoPushToken: row.ExpoPushToken, ExpoEnabled: row.ExpoEnabled, NotificationAlerts: row.NotificationAlerts,
		CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339), UpdatedAt: row.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (r *NotificationSettingsRepo) GetNotificationSettings(ctx context.Context) (*NotificationSettings, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, err := r.queries.GetGlobalNotificationSettings(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		now := time.Now().UTC()
		defaultSettings := &NotificationSettings{
			ID:                 "global",
			NotificationAlerts: true,
			SMTPPort:           587,
			CreatedAt:          now.Format(time.RFC3339),
			UpdatedAt:          now.Format(time.RFC3339),
		}
		_ = r.queries.CreateNotificationSettings(ctx, settingsToCreateParams(defaultSettings, now))
		return defaultSettings, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get notification settings: %w", err)
	}
	return mapNotificationSettings(row), nil
}

func (r *NotificationSettingsRepo) UpdateNotificationSettings(ctx context.Context, cfg *NotificationSettings) error {
	if cfg.ID == "" {
		cfg.ID = "global"
	}
	now := time.Now().UTC()
	cfg.UpdatedAt = now.Format(time.RFC3339)
	r.mu.Lock()
	defer r.mu.Unlock()
	err := r.queries.UpsertNotificationSettings(ctx, store.UpsertNotificationSettingsParams(settingsToCreateParams(cfg, now)))
	if err != nil {
		return fmt.Errorf("failed to update notification settings: %w", err)
	}
	return nil
}

func (r *NotificationSettingsRepo) ListSubscriptions(ctx context.Context, userID, orgID string) ([]NotificationSubscription, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	rows, err := r.queries.ListNotificationSubscriptions(ctx, store.ListNotificationSubscriptionsParams{
		UserID:  userID,
		Column2: orgID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list notification subscriptions: %w", err)
	}

	subs := make([]NotificationSubscription, 0, len(rows))
	for _, row := range rows {
		sub := NotificationSubscription{
			ID:             row.ID,
			UserID:         row.UserID,
			OrganizationID: row.OrganizationID,
			Category:       row.Category,
			Enabled:        row.Enabled,
			CreatedAt:      row.CreatedAt,
			UpdatedAt:      row.UpdatedAt,
		}
		if len(row.Channels) > 0 {
			_ = json.Unmarshal(row.Channels, &sub.Channels)
		}
		if sub.Channels == nil {
			sub.Channels = []string{}
		}
		subs = append(subs, sub)
	}
	return subs, nil
}

func (r *NotificationSettingsRepo) UpsertSubscription(ctx context.Context, sub *NotificationSubscription) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if sub.ID == "" {
		sub.ID = uuid.NewString()
	}
	channelsJSON, err := json.Marshal(sub.Channels)
	if err != nil {
		channelsJSON = []byte("[]")
	}

	err = r.queries.UpsertNotificationSubscription(ctx, store.UpsertNotificationSubscriptionParams{
		ID:             sub.ID,
		UserID:         sub.UserID,
		OrganizationID: sub.OrganizationID,
		Category:       sub.Category,
		Channels:       json.RawMessage(channelsJSON),
		Enabled:        sub.Enabled,
	})
	if err != nil {
		return fmt.Errorf("failed to upsert notification subscription: %w", err)
	}
	return nil
}

func (r *NotificationSettingsRepo) ListDefaults(ctx context.Context, orgID string) ([]NotificationDefault, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	rows, err := r.queries.ListNotificationDefaults(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to list notification defaults: %w", err)
	}

	defs := make([]NotificationDefault, 0, len(rows))
	for _, row := range rows {
		def := NotificationDefault{
			OrganizationID: row.OrganizationID,
			Category:       row.Category,
			Enabled:        row.Enabled,
			UpdatedAt:      row.UpdatedAt,
		}
		if len(row.Channels) > 0 {
			_ = json.Unmarshal(row.Channels, &def.Channels)
		}
		if def.Channels == nil {
			def.Channels = []string{}
		}
		defs = append(defs, def)
	}
	return defs, nil
}

func (r *NotificationSettingsRepo) UpsertDefault(ctx context.Context, def *NotificationDefault) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	channelsJSON, err := json.Marshal(def.Channels)
	if err != nil {
		channelsJSON = []byte("[]")
	}

	err = r.queries.UpsertNotificationDefault(ctx, store.UpsertNotificationDefaultParams{
		OrganizationID: def.OrganizationID,
		Category:       def.Category,
		Channels:       json.RawMessage(channelsJSON),
		Enabled:        def.Enabled,
	})
	if err != nil {
		return fmt.Errorf("failed to upsert notification default: %w", err)
	}
	return nil
}
