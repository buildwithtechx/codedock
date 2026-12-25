package support

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
)

type Repository interface {
	CreateTicket(ctx context.Context, t *CloudSupportTicketRecord) error
	GetTicket(ctx context.Context, id, accountID string) (*CloudSupportTicketRecord, []*CloudSupportMessageRecord, error)
	ListTickets(ctx context.Context, accountID string, status CloudSupportStatus, search string, limit int, before string) ([]*CloudSupportTicketRecord, error)
	AddMessage(ctx context.Context, m *CloudSupportMessageRecord, updatedAt time.Time) error
	UpdateStatus(ctx context.Context, id, accountID string, status CloudSupportStatus, updatedAt time.Time) (*CloudSupportTicketRecord, []*CloudSupportMessageRecord, error)
}

type PostgresRepository struct {
	db *sqlx.DB
}

func NewRepository(db *sql.DB) *PostgresRepository {
	if db == nil {
		return nil
	}
	return &PostgresRepository{db: sqlx.NewDb(db, "pgx")}
}

func (r *PostgresRepository) CreateTicket(ctx context.Context, t *CloudSupportTicketRecord) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO support_tickets (id, account_id, subject, category, status, message, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		t.ID, t.AccountID, t.Subject, string(t.Category), string(t.Status), t.Message, t.CreatedAt, t.UpdatedAt)
	return err
}

func (r *PostgresRepository) listMessages(ctx context.Context, ticketID string) ([]*CloudSupportMessageRecord, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, ticket_id, author, body, created_at
		FROM support_messages WHERE ticket_id = $1 ORDER BY created_at ASC`, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]*CloudSupportMessageRecord, 0)
	for rows.Next() {
		var m CloudSupportMessageRecord
		var author string
		if err := rows.Scan(&m.ID, &m.TicketID, &author, &m.Body, &m.CreatedAt); err != nil {
			return nil, err
		}
		m.Author = CloudSupportAuthor(author)
		list = append(list, &m)
	}
	return list, rows.Err()
}

func (r *PostgresRepository) GetTicket(ctx context.Context, id, accountID string) (*CloudSupportTicketRecord, []*CloudSupportMessageRecord, error) {
	var t CloudSupportTicketRecord
	var cat, status string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, account_id, subject, category, status, message, created_at, updated_at
		FROM support_tickets WHERE id = $1 AND account_id = $2`, id, accountID).
		Scan(&t.ID, &t.AccountID, &t.Subject, &cat, &status, &t.Message, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	t.Category = CloudSupportCategory(cat)
	t.Status = CloudSupportStatus(status)
	msgs, err := r.listMessages(ctx, id)
	return &t, msgs, err
}

func (r *PostgresRepository) ListTickets(ctx context.Context, accountID string, status CloudSupportStatus, search string, limit int, before string) ([]*CloudSupportTicketRecord, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, account_id, subject, category, status, message, created_at, updated_at
		FROM support_tickets
		WHERE account_id = $1
		  AND ($2 = '' OR status = $2)
		  AND ($3 = '' OR LOWER(subject) LIKE '%' || LOWER($3) || '%' OR LOWER(message) LIKE '%' || LOWER($3) || '%')
		  AND ($4 = '' OR created_at < (SELECT created_at FROM support_tickets WHERE id = $4 AND account_id = $1))
		ORDER BY created_at DESC
		LIMIT $5`, accountID, string(status), search, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]*CloudSupportTicketRecord, 0)
	for rows.Next() {
		var t CloudSupportTicketRecord
		var cat, st string
		if err := rows.Scan(&t.ID, &t.AccountID, &t.Subject, &cat, &st, &t.Message, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		t.Category = CloudSupportCategory(cat)
		t.Status = CloudSupportStatus(st)
		list = append(list, &t)
	}
	return list, rows.Err()
}

func (r *PostgresRepository) AddMessage(ctx context.Context, m *CloudSupportMessageRecord, updatedAt time.Time) error {
	if _, err := r.db.ExecContext(ctx, `
		INSERT INTO support_messages (id, ticket_id, author, body, created_at)
		VALUES ($1, $2, $3, $4, $5)`,
		m.ID, m.TicketID, string(m.Author), m.Body, m.CreatedAt); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `UPDATE support_tickets SET updated_at = $2 WHERE id = $1`, m.TicketID, updatedAt)
	return err
}

func (r *PostgresRepository) UpdateStatus(ctx context.Context, id, accountID string, status CloudSupportStatus, updatedAt time.Time) (*CloudSupportTicketRecord, []*CloudSupportMessageRecord, error) {
	if _, err := r.db.ExecContext(ctx, `
		UPDATE support_tickets SET status = $3, updated_at = $4 WHERE id = $1 AND account_id = $2`,
		id, accountID, string(status), updatedAt); err != nil {
		return nil, nil, err
	}
	return r.GetTicket(ctx, id, accountID)
}
