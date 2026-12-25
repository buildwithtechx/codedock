package chatapps

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"codedock/backend/internal/store"
)

type Repository interface {
	CreateConnection(ctx context.Context, conn *ChatAppConnection) error
	GetConnection(ctx context.Context, id string) (*ChatAppConnection, error)
	ListConnectionsByUser(ctx context.Context, userID string) ([]*ChatAppConnection, error)
	UpdateConnection(ctx context.Context, conn *ChatAppConnection) error
	DeleteConnection(ctx context.Context, id string) error

	CreateIdentity(ctx context.Context, identity *ChatAppIdentity) error
	GetIdentityByExternal(ctx context.Context, connectionID string, extUserID string) (*ChatAppIdentity, error)
	ListIdentitiesByConnection(ctx context.Context, connectionID string) ([]*ChatAppIdentity, error)
	DeleteIdentity(ctx context.Context, id string) error

	CreateChallenge(ctx context.Context, ch *ChatAppChallenge) error
	GetChallengeByToken(ctx context.Context, token string) (*ChatAppChallenge, error)
	VerifyChallenge(ctx context.Context, token string, code string) (*ChatAppChallenge, error)

	CreateCommand(ctx context.Context, cmd *ChatAppCommand) error
	GetCommandByConfirmationToken(ctx context.Context, token string) (*ChatAppCommand, error)
	MarkCommandConfirmed(ctx context.Context, id string, response string) error
}

type repo struct {
	db      *sql.DB
	queries *store.Queries
}

func NewRepository(db *sql.DB) Repository {
	if db == nil {
		return &repo{}
	}
	return &repo{db: db, queries: store.New(db)}
}

func nullStringPtr(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *s, Valid: true}
}

func nullTimePtr(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

func mapChatConnection(row store.ChatAppConnection) *ChatAppConnection {
	conn := &ChatAppConnection{
		ID: row.ID, UserID: row.UserID, Provider: ChatAppProvider(row.Provider),
		Transport: ChatAppTransport(row.Transport), Purpose: ChatAppPurpose(row.Purpose),
		Name: row.Name, BotUsername: row.BotUsername, CredentialsEncrypted: row.CredentialsEncrypted,
		Enabled: row.Enabled, Status: ChatAppStatus(row.Status), CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if row.LastError.Valid {
		s := row.LastError.String
		conn.LastError = &s
	}
	if row.LastEventAt.Valid {
		t := row.LastEventAt.Time
		conn.LastEventAt = &t
	}
	if len(row.Config) > 0 {
		_ = json.Unmarshal(row.Config, &conn.Config)
	}
	if conn.Config == nil {
		conn.Config = make(map[string]any)
	}
	return conn
}

func mapChatIdentity(row store.ChatAppIdentity) *ChatAppIdentity {
	idt := &ChatAppIdentity{
		ID: row.ID, ConnectionID: row.ConnectionID, UserID: row.UserID, Provider: ChatAppProvider(row.Provider),
		ExternalUserID: row.ExternalUserID, ExternalUsername: row.ExternalUsername, Role: row.Role,
		Active: row.Active, PairedAt: row.PairedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if len(row.Permissions) > 0 {
		_ = json.Unmarshal(row.Permissions, &idt.Permissions)
	}
	return idt
}

func (r *repo) CreateConnection(ctx context.Context, conn *ChatAppConnection) error {
	configJSON, err := json.Marshal(conn.Config)
	if err != nil {
		configJSON = []byte("{}")
	}
	now := time.Now().UTC()
	if conn.CreatedAt.IsZero() {
		conn.CreatedAt = now
	}
	conn.UpdatedAt = now
	return r.queries.CreateChatAppConnection(ctx, store.CreateChatAppConnectionParams{
		ID: conn.ID, UserID: conn.UserID, Provider: string(conn.Provider), Transport: string(conn.Transport),
		Purpose: string(conn.Purpose), Name: conn.Name, BotUsername: conn.BotUsername,
		CredentialsEncrypted: conn.CredentialsEncrypted, Config: json.RawMessage(configJSON),
		Enabled: conn.Enabled, Status: string(conn.Status), LastError: nullStringPtr(conn.LastError),
		LastEventAt: nullTimePtr(conn.LastEventAt), CreatedAt: conn.CreatedAt, UpdatedAt: conn.UpdatedAt,
	})
}

func (r *repo) GetConnection(ctx context.Context, id string) (*ChatAppConnection, error) {
	row, err := r.queries.GetChatAppConnectionByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get chat connection: %w", err)
	}
	return mapChatConnection(row), nil
}

func (r *repo) ListConnectionsByUser(ctx context.Context, userID string) ([]*ChatAppConnection, error) {
	rows, err := r.queries.ListChatAppConnectionsByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list chat connections: %w", err)
	}
	list := make([]*ChatAppConnection, 0, len(rows))
	for _, row := range rows {
		list = append(list, mapChatConnection(row))
	}
	return list, nil
}

func (r *repo) UpdateConnection(ctx context.Context, conn *ChatAppConnection) error {
	configJSON, err := json.Marshal(conn.Config)
	if err != nil {
		configJSON = []byte("{}")
	}
	conn.UpdatedAt = time.Now().UTC()
	return r.queries.UpdateChatAppConnection(ctx, store.UpdateChatAppConnectionParams{
		ID: conn.ID, Transport: string(conn.Transport), Purpose: string(conn.Purpose),
		Name: conn.Name, BotUsername: conn.BotUsername, CredentialsEncrypted: conn.CredentialsEncrypted,
		Config: json.RawMessage(configJSON), Enabled: conn.Enabled, Status: string(conn.Status),
		LastError: nullStringPtr(conn.LastError), LastEventAt: nullTimePtr(conn.LastEventAt), UpdatedAt: conn.UpdatedAt,
	})
}

func (r *repo) DeleteConnection(ctx context.Context, id string) error {
	return r.queries.DeleteChatAppConnection(ctx, id)
}

func (r *repo) CreateIdentity(ctx context.Context, identity *ChatAppIdentity) error {
	permsJSON, err := json.Marshal(identity.Permissions)
	if err != nil {
		permsJSON = []byte("[]")
	}
	now := time.Now().UTC()
	if identity.CreatedAt.IsZero() {
		identity.CreatedAt = now
	}
	if identity.PairedAt.IsZero() {
		identity.PairedAt = now
	}
	identity.UpdatedAt = now
	return r.queries.UpsertChatAppIdentity(ctx, store.UpsertChatAppIdentityParams{
		ID: identity.ID, ConnectionID: identity.ConnectionID, UserID: identity.UserID,
		Provider: string(identity.Provider), ExternalUserID: identity.ExternalUserID,
		ExternalUsername: identity.ExternalUsername, Role: identity.Role, Permissions: json.RawMessage(permsJSON),
		Active: identity.Active, PairedAt: identity.PairedAt, CreatedAt: identity.CreatedAt, UpdatedAt: identity.UpdatedAt,
	})
}

func (r *repo) GetIdentityByExternal(ctx context.Context, connectionID string, extUserID string) (*ChatAppIdentity, error) {
	row, err := r.queries.GetActiveChatAppIdentityByExternal(ctx, store.GetActiveChatAppIdentityByExternalParams{
		ConnectionID:   connectionID,
		ExternalUserID: extUserID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get chat identity: %w", err)
	}
	return mapChatIdentity(row), nil
}

func (r *repo) ListIdentitiesByConnection(ctx context.Context, connectionID string) ([]*ChatAppIdentity, error) {
	rows, err := r.queries.ListChatAppIdentitiesByConnection(ctx, connectionID)
	if err != nil {
		return nil, fmt.Errorf("list chat identities: %w", err)
	}
	list := make([]*ChatAppIdentity, 0, len(rows))
	for _, row := range rows {
		list = append(list, mapChatIdentity(row))
	}
	return list, nil
}

func (r *repo) DeleteIdentity(ctx context.Context, id string) error {
	return r.queries.DeleteChatAppIdentity(ctx, id)
}
