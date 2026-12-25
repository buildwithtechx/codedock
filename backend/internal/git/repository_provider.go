package git

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"codedock/backend/internal/store"

	"github.com/google/uuid"
)

type gitProviderRepo struct {
	queries *store.Queries
	vault   Encryptor
}

func NewGitProviderRepository(db *sql.DB, vault Encryptor) GitProviderRepository {
	return &gitProviderRepo{queries: store.New(db), vault: vault}
}

func (r *gitProviderRepo) mapProvider(row store.UserGitProvider) *GitProviderConfig {
	token := row.EncryptedAccessToken
	if r.vault != nil && token != "" {
		if dec, err := r.vault.Decrypt(token); err == nil {
			token = dec
		}
	}
	return &GitProviderConfig{
		ID:          row.ID,
		UserID:      row.UserID,
		Provider:    row.Provider,
		AccessToken: token,
		AccountName: row.AccountName,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func (r *gitProviderRepo) SaveProvider(ctx context.Context, gp *GitProviderConfig) error {
	if gp.ID == "" {
		gp.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	gp.CreatedAt = now
	gp.UpdatedAt = now

	encryptedToken := gp.AccessToken
	if r.vault != nil && gp.AccessToken != "" {
		enc, err := r.vault.Encrypt(gp.AccessToken)
		if err != nil {
			return err
		}
		encryptedToken = enc
	}

	return r.queries.UpsertUserGitProvider(ctx, store.UpsertUserGitProviderParams{
		ID:                   gp.ID,
		UserID:               gp.UserID,
		Provider:             gp.Provider,
		EncryptedAccessToken: encryptedToken,
		AccountName:          gp.AccountName,
		CreatedAt:            gp.CreatedAt,
		UpdatedAt:            gp.UpdatedAt,
	})
}

func (r *gitProviderRepo) GetProvider(ctx context.Context, userID, provider string) (*GitProviderConfig, error) {
	if userID == "" {
		return r.GetAnyProviderByType(ctx, provider)
	}
	row, err := r.queries.GetUserGitProvider(ctx, store.GetUserGitProviderParams{
		UserID:   userID,
		Provider: provider,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return r.mapProvider(row), nil
}

func (r *gitProviderRepo) GetAnyProviderByType(ctx context.Context, provider string) (*GitProviderConfig, error) {
	row, err := r.queries.GetAnyGitProviderByType(ctx, provider)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProviderNotFound
		}
		return nil, err
	}
	return r.mapProvider(row), nil
}

func (r *gitProviderRepo) ListProvidersByUser(ctx context.Context, userID string) ([]*GitProviderConfig, error) {
	rows, err := r.queries.ListUserGitProviders(ctx, userID)
	if err != nil {
		return nil, err
	}
	list := make([]*GitProviderConfig, 0, len(rows))
	for _, row := range rows {
		list = append(list, r.mapProvider(row))
	}
	return list, nil
}

func (r *gitProviderRepo) DeleteProvider(ctx context.Context, userID, provider string) error {
	return r.queries.DeleteUserGitProvider(ctx, store.DeleteUserGitProviderParams{
		UserID:   userID,
		Provider: provider,
	})
}
