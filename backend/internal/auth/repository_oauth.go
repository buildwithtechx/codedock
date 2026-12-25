package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"codedock/backend/internal/store"
	"codedock/backend/internal/utils"
)

type OAuthRepo struct {
	queries *store.Queries
}

func NewOAuthRepo(db *sql.DB) *OAuthRepo {
	return &OAuthRepo{queries: store.New(db)}
}

func toOAuthProviderConfig(id, providerName string, enabled, allowSignup bool, clientID, clientSecret, redirectURI, baseURL, tenant string, createdAt, updatedAt time.Time) OAuthProviderConfig {
	return OAuthProviderConfig{
		ID:           id,
		ProviderName: providerName,
		Enabled:      enabled,
		AllowSignup:  allowSignup,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  redirectURI,
		BaseURL:      baseURL,
		Tenant:       tenant,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
	}
}

func (r *OAuthRepo) ListProviders(ctx context.Context) ([]OAuthProviderConfig, error) {
	rows, err := r.queries.ListOAuthProviders(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list oauth providers: %w", err)
	}
	providers := make([]OAuthProviderConfig, 0, len(rows))
	for _, row := range rows {
		providers = append(providers, toOAuthProviderConfig(row.ID, row.ProviderName, row.Enabled, row.AllowSignup, row.ClientID, row.ClientSecret, row.RedirectUri, row.BaseUrl, row.Tenant, row.CreatedAt, row.UpdatedAt))
	}
	return providers, nil
}

func (r *OAuthRepo) GetProvider(ctx context.Context, idOrName string) (*OAuthProviderConfig, error) {
	row, err := r.queries.GetOAuthProvider(ctx, store.GetOAuthProviderParams{
		ID:           idOrName,
		ProviderName: idOrName,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, utils.NewNotFoundError("Provider", idOrName)
		}
		return nil, fmt.Errorf("failed to get oauth provider: %w", err)
	}
	p := toOAuthProviderConfig(row.ID, row.ProviderName, row.Enabled, row.AllowSignup, row.ClientID, row.ClientSecret, row.RedirectUri, row.BaseUrl, row.Tenant, row.CreatedAt, row.UpdatedAt)
	return &p, nil
}

func (r *OAuthRepo) SaveProvider(ctx context.Context, p *OAuthProviderConfig) error {
	now := time.Now().UTC()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	err := r.queries.UpsertOAuthProvider(ctx, store.UpsertOAuthProviderParams{
		ID:           p.ID,
		ProviderName: p.ProviderName,
		Enabled:      p.Enabled,
		AllowSignup:  p.AllowSignup,
		ClientID:     p.ClientID,
		ClientSecret: p.ClientSecret,
		RedirectUri:  p.RedirectURI,
		BaseUrl:      p.BaseURL,
		Tenant:       p.Tenant,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("failed to save oauth provider: %w", err)
	}
	return nil
}

func (r *OAuthRepo) GetUserTOTPSecret(ctx context.Context, userID string) (string, []string, error) {
	row, err := r.queries.GetUserTOTPSecret(ctx, userID)
	if err != nil {
		return "", nil, fmt.Errorf("failed to get totp secret: %w", err)
	}
	var codes []string
	if row.RecoveryCodes != "" {
		for _, part := range strings.Split(row.RecoveryCodes, ",") {
			if part = strings.TrimSpace(part); part != "" {
				codes = append(codes, part)
			}
		}
	}
	return row.TotpSecret, codes, nil
}

func (r *OAuthRepo) UpdateUserTOTP(ctx context.Context, userID string, enabled bool, secret string, recoveryCodes []string) error {
	err := r.queries.UpdateUserTOTP(ctx, store.UpdateUserTOTPParams{
		TotpEnabled:   enabled,
		TotpSecret:    secret,
		RecoveryCodes: strings.Join(recoveryCodes, ","),
		ID:            userID,
	})
	if err != nil {
		return fmt.Errorf("failed to update user totp: %w", err)
	}
	return nil
}
