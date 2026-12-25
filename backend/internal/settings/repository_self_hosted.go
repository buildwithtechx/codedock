package settings

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"codedock/backend/internal/config"
	"codedock/backend/internal/store"
)

type SelfHostedConfig = config.SelfHostedConfig

type SelfHostedRepo struct {
	queries *store.Queries
}

func NewSelfHostedRepo(db *sql.DB) *SelfHostedRepo {
	return &SelfHostedRepo{queries: store.New(db)}
}

func (r *SelfHostedRepo) Load(ctx context.Context) (*config.SelfHostedConfig, error) {
	row, err := r.queries.GetSelfHostedConfig(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return &config.SelfHostedConfig{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load self-hosted configuration: %w", err)
	}
	return &config.SelfHostedConfig{
		JWTSecret:      row.JwtSecret,
		RefreshSecret:  row.RefreshSecret,
		TelemetrySalt:  row.TelemetrySalt,
		TLSEmail:       row.TlsEmail,
		WildcardDomain: row.WildcardDomain,
	}, nil
}

func (r *SelfHostedRepo) Save(ctx context.Context, stored *config.SelfHostedConfig) error {
	err := r.queries.UpsertSelfHostedConfig(ctx, store.UpsertSelfHostedConfigParams{
		JwtSecret:      stored.JWTSecret,
		RefreshSecret:  stored.RefreshSecret,
		TelemetrySalt:  stored.TelemetrySalt,
		TlsEmail:       stored.TLSEmail,
		WildcardDomain: stored.WildcardDomain,
	})
	if err != nil {
		return fmt.Errorf("save self-hosted configuration: %w", err)
	}
	return nil
}
