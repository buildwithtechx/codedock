package support

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"codedock/backend/internal/store"
)

// SupportBlock represents an email or IP intake block rule.
type SupportBlock struct {
	Key       string    `json:"key"`
	Kind      string    `json:"kind"`
	Value     string    `json:"value"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"createdAt"`
}

// Repository defines persistence operations for cloud support tickets, outbox messages, and blocks.
type Repository interface {
	CreateTicket(ctx context.Context, t *CloudSupportTicketRecord) error
	GetTicket(ctx context.Context, id, accountID string) (*CloudSupportTicketRecord, []*CloudSupportMessageRecord, error)
	ListTickets(ctx context.Context, accountID string, status CloudSupportStatus, search string, limit int, before string) ([]*CloudSupportTicketRecord, error)
	AddMessage(ctx context.Context, m *CloudSupportMessageRecord, updatedAt time.Time) error
	UpdateStatus(ctx context.Context, id, accountID string, status CloudSupportStatus, updatedAt time.Time) (*CloudSupportTicketRecord, []*CloudSupportMessageRecord, error)

	ClaimPendingMessages(ctx context.Context, maxAttempts int32, now, leaseUntil time.Time, limit int32, leaseID string) ([]*CloudSupportMessageRecord, error)
	MarkMessageDelivered(ctx context.Context, id, leaseID string, deliveredAt time.Time) error
	MarkMessageFailed(ctx context.Context, id, leaseID, lastError string, nextAttemptAt time.Time) error

	IsBlocked(ctx context.Context, email, ip string) (bool, error)
	UpsertBlock(ctx context.Context, block SupportBlock) error
	DeleteBlock(ctx context.Context, key string) (bool, error)
	ListBlocks(ctx context.Context) ([]SupportBlock, error)
}

// PostgresRepository implements Repository using sqlc-generated queries.
type PostgresRepository struct {
	db      *sql.DB
	queries *store.Queries
}

func NewRepository(db *sql.DB) *PostgresRepository {
	if db == nil {
		return nil
	}
	return &PostgresRepository{
		db:      db,
		queries: store.New(db),
	}
}

func (r *PostgresRepository) CreateTicket(ctx context.Context, t *CloudSupportTicketRecord) error {
	return r.queries.CreateSupportTicket(ctx, store.CreateSupportTicketParams{
		ID:        t.ID,
		AccountID: t.AccountID,
		Subject:   t.Subject,
		Category:  string(t.Category),
		Status:    string(t.Status),
		Message:   t.Message,
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	})
}

func mapMessageFields(id, ticketID, author, body, kind string, resolve bool, attempts int32, leaseID sql.NullString, lastError string, deliveredAt sql.NullTime, createdAt time.Time) *CloudSupportMessageRecord {
	var delivered *time.Time
	if deliveredAt.Valid {
		t := deliveredAt.Time
		delivered = &t
	}
	return &CloudSupportMessageRecord{
		ID:        id,
		TicketID:  ticketID,
		Author:    CloudSupportAuthor(author),
		Body:      body,
		Kind:      kind,
		Resolve:   resolve,
		Attempts:  int(attempts),
		LeaseID:   leaseID.String,
		LastError: lastError,
		Delivered: delivered,
		CreatedAt: createdAt,
	}
}

func (r *PostgresRepository) listMessages(ctx context.Context, ticketID string) ([]*CloudSupportMessageRecord, error) {
	rows, err := r.queries.ListSupportMessagesByTicket(ctx, ticketID)
	if err != nil {
		return nil, err
	}
	list := make([]*CloudSupportMessageRecord, 0, len(rows))
	for _, m := range rows {
		list = append(list, mapMessageFields(m.ID, m.TicketID, m.Author, m.Body, m.Kind, m.Resolve, m.Attempts, m.LeaseID, m.LastError, m.DeliveredAt, m.CreatedAt))
	}
	return list, nil
}

func (r *PostgresRepository) GetTicket(ctx context.Context, id, accountID string) (*CloudSupportTicketRecord, []*CloudSupportMessageRecord, error) {
	row, err := r.queries.GetSupportTicket(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if row.AccountID != accountID {
		return nil, nil, nil
	}
	t := &CloudSupportTicketRecord{
		ID:        row.ID,
		AccountID: row.AccountID,
		Subject:   row.Subject,
		Category:  CloudSupportCategory(row.Category),
		Status:    CloudSupportStatus(row.Status),
		Message:   row.Message,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
	msgs, err := r.listMessages(ctx, id)
	return t, msgs, err
}

func (r *PostgresRepository) ListTickets(ctx context.Context, accountID string, status CloudSupportStatus, search string, limit int, before string) ([]*CloudSupportTicketRecord, error) {
	rows, err := r.queries.ListSupportTicketsByAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}
	var beforeTime *time.Time
	var beforeID string
	if before != "" {
		for _, row := range rows {
			if row.ID == before {
				t := row.CreatedAt
				beforeTime = &t
				beforeID = row.ID
				break
			}
		}
	}
	list := make([]*CloudSupportTicketRecord, 0, len(rows))
	for _, row := range rows {
		if status != "" && CloudSupportStatus(row.Status) != status {
			continue
		}
		if search != "" && !matchesSearch(row.Subject, row.Message, search) {
			continue
		}
		if beforeTime != nil {
			if row.CreatedAt.After(*beforeTime) {
				continue
			}
			if row.CreatedAt.Equal(*beforeTime) && row.ID >= beforeID {
				continue
			}
		}
		list = append(list, &CloudSupportTicketRecord{
			ID:        row.ID,
			AccountID: row.AccountID,
			Subject:   row.Subject,
			Category:  CloudSupportCategory(row.Category),
			Status:    CloudSupportStatus(row.Status),
			Message:   row.Message,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
		})
		if limit > 0 && len(list) >= limit {
			break
		}
	}
	return list, nil
}

func (r *PostgresRepository) AddMessage(ctx context.Context, m *CloudSupportMessageRecord, updatedAt time.Time) error {
	kind := m.Kind
	if kind == "" {
		if m.Author == CloudSupportAuthorCustomer {
			kind = "customer_reply"
		} else {
			kind = "reply"
		}
	}
	if err := r.queries.CreateSupportMessage(ctx, store.CreateSupportMessageParams{
		ID:            m.ID,
		TicketID:      m.TicketID,
		Author:        string(m.Author),
		Body:          m.Body,
		Kind:          kind,
		Resolve:       m.Resolve,
		NextAttemptAt: sql.NullTime{Time: m.CreatedAt, Valid: true},
		CreatedAt:     m.CreatedAt,
	}); err != nil {
		return err
	}
	return r.queries.TouchSupportTicket(ctx, store.TouchSupportTicketParams{
		ID:        m.TicketID,
		UpdatedAt: updatedAt,
	})
}

func (r *PostgresRepository) UpdateStatus(ctx context.Context, id, accountID string, status CloudSupportStatus, updatedAt time.Time) (*CloudSupportTicketRecord, []*CloudSupportMessageRecord, error) {
	t, _, err := r.GetTicket(ctx, id, accountID)
	if err != nil || t == nil {
		return nil, nil, err
	}
	if err := r.queries.UpdateSupportTicketStatus(ctx, store.UpdateSupportTicketStatusParams{
		ID:        id,
		Status:    string(status),
		UpdatedAt: updatedAt,
	}); err != nil {
		return nil, nil, err
	}
	return r.GetTicket(ctx, id, accountID)
}

func (r *PostgresRepository) ClaimPendingMessages(ctx context.Context, maxAttempts int32, now, leaseUntil time.Time, limit int32, leaseID string) ([]*CloudSupportMessageRecord, error) {
	rows, err := r.queries.ClaimPendingSupportMessages(ctx, store.ClaimPendingSupportMessagesParams{
		Attempts:        maxAttempts,
		NextAttemptAt:   sql.NullTime{Time: now, Valid: true},
		Limit:           limit,
		LeaseID:         sql.NullString{String: leaseID, Valid: true},
		NextAttemptAt_2: sql.NullTime{Time: leaseUntil, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	out := make([]*CloudSupportMessageRecord, 0, len(rows))
	for _, m := range rows {
		out = append(out, mapMessageFields(m.ID, m.TicketID, m.Author, m.Body, m.Kind, m.Resolve, m.Attempts, m.LeaseID, m.LastError, m.DeliveredAt, m.CreatedAt))
	}
	return out, nil
}

func (r *PostgresRepository) MarkMessageDelivered(ctx context.Context, id, leaseID string, deliveredAt time.Time) error {
	return r.queries.MarkSupportMessageDelivered(ctx, store.MarkSupportMessageDeliveredParams{
		ID:          id,
		DeliveredAt: sql.NullTime{Time: deliveredAt, Valid: true},
		LeaseID:     sql.NullString{String: leaseID, Valid: true},
	})
}

func (r *PostgresRepository) MarkMessageFailed(ctx context.Context, id, leaseID, lastError string, nextAttemptAt time.Time) error {
	return r.queries.MarkSupportMessageFailed(ctx, store.MarkSupportMessageFailedParams{
		ID:            id,
		LastError:     lastError,
		NextAttemptAt: sql.NullTime{Time: nextAttemptAt, Valid: true},
		LeaseID:       sql.NullString{String: leaseID, Valid: true},
	})
}

func (r *PostgresRepository) IsBlocked(ctx context.Context, email, ip string) (bool, error) {
	for _, key := range blockLookupKeys(email, ip) {
		if _, err := r.queries.GetSupportBlock(ctx, key); err == nil {
			return true, nil
		} else if !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
	}
	return false, nil
}

func (r *PostgresRepository) UpsertBlock(ctx context.Context, block SupportBlock) error {
	return r.queries.UpsertSupportBlock(ctx, store.UpsertSupportBlockParams{
		Key:       block.Key,
		Kind:      block.Kind,
		Value:     block.Value,
		Reason:    block.Reason,
		CreatedAt: block.CreatedAt,
	})
}

func (r *PostgresRepository) DeleteBlock(ctx context.Context, key string) (bool, error) {
	n, err := r.queries.DeleteSupportBlock(ctx, key)
	return n > 0, err
}

func (r *PostgresRepository) ListBlocks(ctx context.Context) ([]SupportBlock, error) {
	rows, err := r.queries.ListSupportBlocks(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]SupportBlock, 0, len(rows))
	for _, b := range rows {
		out = append(out, SupportBlock{
			Key:       b.Key,
			Kind:      b.Kind,
			Value:     b.Value,
			Reason:    b.Reason,
			CreatedAt: b.CreatedAt,
		})
	}
	return out, nil
}
