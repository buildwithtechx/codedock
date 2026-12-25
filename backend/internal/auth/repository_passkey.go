package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
)

type PasskeyRepo struct {
	queries *store.Queries
}

func NewPasskeyRepo(db *sql.DB) *PasskeyRepo {
	return &PasskeyRepo{queries: store.New(db)}
}

func toNullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

func fromNullTime(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time
	return &t
}

func toPasskeyCredential(row store.PasskeyCredential) *PasskeyCredential {
	return &PasskeyCredential{
		ID:           row.ID,
		UserID:       row.UserID,
		Name:         row.Name,
		CredentialID: row.CredentialID,
		PublicKey:    row.PublicKey,
		Counter:      row.Counter,
		DeviceType:   row.DeviceType,
		BackedUp:     row.BackedUp,
		Transports:   row.Transports,
		AAGUID:       row.Aaguid,
		CreatedAt:    row.CreatedAt,
		LastUsedAt:   fromNullTime(row.LastUsedAt),
	}
}

func (r *PasskeyRepo) CreateCredential(ctx context.Context, cred *PasskeyCredential) error {
	if cred.ID == "" {
		cred.ID = uuid.NewString()
	}
	if cred.CreatedAt.IsZero() {
		cred.CreatedAt = time.Now().UTC()
	}
	err := r.queries.CreatePasskeyCredential(ctx, store.CreatePasskeyCredentialParams{
		ID:           cred.ID,
		UserID:       cred.UserID,
		Name:         cred.Name,
		CredentialID: cred.CredentialID,
		PublicKey:    cred.PublicKey,
		Counter:      cred.Counter,
		DeviceType:   cred.DeviceType,
		BackedUp:     cred.BackedUp,
		Transports:   cred.Transports,
		Aaguid:       cred.AAGUID,
		CreatedAt:    cred.CreatedAt,
		LastUsedAt:   toNullTime(cred.LastUsedAt),
	})
	if err != nil {
		return fmt.Errorf("create passkey credential: %w", err)
	}
	return nil
}

func (r *PasskeyRepo) GetCredentialByID(ctx context.Context, id string) (*PasskeyCredential, error) {
	row, err := r.queries.GetPasskeyCredentialByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("passkey credential not found")
		}
		return nil, fmt.Errorf("get passkey credential by id: %w", err)
	}
	return toPasskeyCredential(row), nil
}

func (r *PasskeyRepo) GetCredentialByCredentialID(ctx context.Context, credentialID string) (*PasskeyCredential, error) {
	row, err := r.queries.GetPasskeyCredentialByCredentialID(ctx, credentialID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("passkey credential not found")
		}
		return nil, fmt.Errorf("get passkey credential by credential id: %w", err)
	}
	return toPasskeyCredential(row), nil
}

func (r *PasskeyRepo) ListCredentialsByUserID(ctx context.Context, userID string) ([]*PasskeyCredential, error) {
	rows, err := r.queries.ListPasskeyCredentialsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list passkey credentials: %w", err)
	}
	var result []*PasskeyCredential
	for _, row := range rows {
		result = append(result, toPasskeyCredential(row))
	}
	return result, nil
}

func (r *PasskeyRepo) UpdateCredentialCounter(ctx context.Context, id string, counter int64, lastUsedAt time.Time) error {
	err := r.queries.UpdatePasskeyCredentialCounter(ctx, store.UpdatePasskeyCredentialCounterParams{
		Counter:    counter,
		LastUsedAt: sql.NullTime{Time: lastUsedAt, Valid: true},
		ID:         id,
	})
	if err != nil {
		return fmt.Errorf("update passkey counter: %w", err)
	}
	return nil
}

func (r *PasskeyRepo) RenameCredential(ctx context.Context, id, userID, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("passkey name cannot be empty")
	}
	rows, err := r.queries.RenamePasskeyCredential(ctx, store.RenamePasskeyCredentialParams{
		Name:   name,
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		return fmt.Errorf("rename passkey credential: %w", err)
	}
	if rows == 0 {
		return errors.New("passkey credential not found or unauthorized")
	}
	return nil
}

func (r *PasskeyRepo) DeleteCredential(ctx context.Context, id, userID string) error {
	rows, err := r.queries.DeletePasskeyCredential(ctx, store.DeletePasskeyCredentialParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		return fmt.Errorf("delete passkey credential: %w", err)
	}
	if rows == 0 {
		return errors.New("passkey credential not found or unauthorized")
	}
	return nil
}

func (r *PasskeyRepo) SaveChallenge(ctx context.Context, challenge *PasskeyChallenge) error {
	if challenge.CreatedAt.IsZero() {
		challenge.CreatedAt = time.Now().UTC()
	}
	_ = r.queries.DeleteExpiredPasskeyChallenges(ctx, time.Now().UTC())
	err := r.queries.CreatePasskeyChallenge(ctx, store.CreatePasskeyChallengeParams{
		Challenge:    challenge.Challenge,
		UserID:       challenge.UserID,
		CeremonyType: challenge.CeremonyType,
		SessionData:  challenge.SessionData,
		CreatedAt:    challenge.CreatedAt,
		ExpiresAt:    challenge.ExpiresAt,
	})
	if err != nil {
		return fmt.Errorf("save passkey challenge: %w", err)
	}
	return nil
}

func (r *PasskeyRepo) GetAndConsumeChallenge(ctx context.Context, challenge, ceremonyType string) (*PasskeyChallenge, error) {
	row, err := r.queries.ConsumePasskeyChallenge(ctx, store.ConsumePasskeyChallengeParams{
		Challenge:    challenge,
		CeremonyType: ceremonyType,
		ExpiresAt:    time.Now().UTC(),
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("challenge expired or not found")
		}
		return nil, fmt.Errorf("consume passkey challenge: %w", err)
	}
	return &PasskeyChallenge{
		Challenge:    row.Challenge,
		UserID:       row.UserID,
		CeremonyType: row.CeremonyType,
		SessionData:  row.SessionData,
		CreatedAt:    row.CreatedAt,
		ExpiresAt:    row.ExpiresAt,
	}, nil
}
