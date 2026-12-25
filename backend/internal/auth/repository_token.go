package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
)

type RefreshTokenRepo struct {
	queries *store.Queries
	mu      sync.Mutex
}

func NewRefreshTokenRepo(db *sql.DB) *RefreshTokenRepo {
	return &RefreshTokenRepo{queries: store.New(db)}
}

func HashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return fmt.Sprintf("%x", h)
}

func (r *RefreshTokenRepo) StoreToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	err := r.queries.UpsertRefreshToken(ctx, store.UpsertRefreshTokenParams{
		ID:        uuid.New().String(),
		TokenHash: tokenHash,
		UserID:    userID,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return fmt.Errorf("store refresh token: %w", err)
	}
	return nil
}

func (r *RefreshTokenRepo) IsRevoked(ctx context.Context, tokenHash string) (bool, error) {
	revokedAt, err := r.queries.GetRefreshTokenRevokedAt(ctx, tokenHash)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check revocation: %w", err)
	}
	return revokedAt.Valid, nil
}

func (r *RefreshTokenRepo) RevokeToken(ctx context.Context, tokenHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.queries.RevokeRefreshToken(ctx, tokenHash); err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}
	return nil
}

func (r *RefreshTokenRepo) RevokeAllForUser(ctx context.Context, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.queries.RevokeAllRefreshTokensForUser(ctx, userID); err != nil {
		return fmt.Errorf("revoke all tokens for user: %w", err)
	}
	return nil
}

func (r *RefreshTokenRepo) PruneExpired(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.queries.PruneExpiredRefreshTokens(ctx, time.Now()); err != nil {
		return fmt.Errorf("prune expired tokens: %w", err)
	}
	return nil
}
