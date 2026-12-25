package ai

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"codedock/backend/internal/store"
)

type repo struct {
	queries *store.Queries
	mu      sync.Mutex
}

func NewRepository(db *sql.DB) Repository {
	return &repo{queries: store.New(db)}
}

func parseTimeOrDefault(value string, fallback time.Time) time.Time {
	if value == "" {
		return fallback
	}
	if t, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return t.UTC()
	}
	return fallback
}

func fromAISettingsRow(row store.GetAISettingsRow) *AISettings {
	return &AISettings{
		ID:              row.ID,
		DefaultProvider: row.DefaultProvider,
		OpenAIKey:       row.OpenaiKey,
		OpenAIModel:     row.OpenaiModel,
		AnthropicKey:    row.AnthropicKey,
		AnthropicModel:  row.AnthropicModel,
		GoogleKey:       row.GoogleKey,
		GoogleModel:     row.GoogleModel,
		MistralKey:      row.MistralKey,
		MistralModel:    row.MistralModel,
		GroqKey:         row.GroqKey,
		GroqModel:       row.GroqModel,
		DeepSeekKey:     row.DeepseekKey,
		DeepSeekModel:   row.DeepseekModel,
		XAIKey:          row.XaiKey,
		XAIModel:        row.XaiModel,
		MoonshotKey:     row.MoonshotKey,
		MoonshotModel:   row.MoonshotModel,
		CreatedAt:       row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:       row.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toUpsertAISettingsParams(cfg *AISettings, createdAt, updatedAt time.Time) store.UpsertAISettingsParams {
	return store.UpsertAISettingsParams{
		ID:              cfg.ID,
		DefaultProvider: cfg.DefaultProvider,
		OpenaiKey:       cfg.OpenAIKey,
		OpenaiModel:     cfg.OpenAIModel,
		AnthropicKey:    cfg.AnthropicKey,
		AnthropicModel:  cfg.AnthropicModel,
		GoogleKey:       cfg.GoogleKey,
		GoogleModel:     cfg.GoogleModel,
		MistralKey:      cfg.MistralKey,
		MistralModel:    cfg.MistralModel,
		GroqKey:         cfg.GroqKey,
		GroqModel:       cfg.GroqModel,
		DeepseekKey:     cfg.DeepSeekKey,
		DeepseekModel:   cfg.DeepSeekModel,
		XaiKey:          cfg.XAIKey,
		XaiModel:        cfg.XAIModel,
		MoonshotKey:     cfg.MoonshotKey,
		MoonshotModel:   cfg.MoonshotModel,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	}
}

func (r *repo) GetAISettings(ctx context.Context) (*AISettings, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, err := r.queries.GetAISettings(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		now := time.Now().UTC()
		formatted := now.Format(time.RFC3339)
		defaultSettings := &AISettings{
			ID:              "global",
			DefaultProvider: ProviderNone,
			CreatedAt:       formatted,
			UpdatedAt:       formatted,
		}
		params := store.CreateAISettingsParams(toUpsertAISettingsParams(defaultSettings, now, now))
		_ = r.queries.CreateAISettings(ctx, params)
		return defaultSettings, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get ai settings: %w", err)
	}
	return fromAISettingsRow(row), nil
}

func (r *repo) UpdateAISettings(ctx context.Context, cfg *AISettings) error {
	if cfg.ID == "" {
		cfg.ID = "global"
	}
	now := time.Now().UTC()
	formatted := now.Format(time.RFC3339)
	if cfg.CreatedAt == "" {
		cfg.CreatedAt = formatted
	}
	cfg.UpdatedAt = formatted
	createdAt := parseTimeOrDefault(cfg.CreatedAt, now)
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.queries.UpsertAISettings(ctx, toUpsertAISettingsParams(cfg, createdAt, now)); err != nil {
		return fmt.Errorf("failed to update ai settings: %w", err)
	}
	return nil
}
