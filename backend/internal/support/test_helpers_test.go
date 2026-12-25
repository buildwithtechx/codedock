package support

import (
	"context"
	"strings"
	"time"
)

type memorySupportRepo struct {
	tickets  map[string]*CloudSupportTicketRecord
	messages map[string][]*CloudSupportMessageRecord
}

func newMemorySupportRepo() *memorySupportRepo {
	return &memorySupportRepo{
		tickets:  make(map[string]*CloudSupportTicketRecord),
		messages: make(map[string][]*CloudSupportMessageRecord),
	}
}

func (m *memorySupportRepo) CreateTicket(_ context.Context, t *CloudSupportTicketRecord) error {
	m.tickets[t.ID] = t
	return nil
}

func (m *memorySupportRepo) GetTicket(_ context.Context, id, accountID string) (*CloudSupportTicketRecord, []*CloudSupportMessageRecord, error) {
	t := m.tickets[id]
	if t == nil || t.AccountID != accountID {
		return nil, nil, nil
	}
	return t, m.messages[id], nil
}

func (m *memorySupportRepo) ListTickets(_ context.Context, accountID string, status CloudSupportStatus, search string, limit int, _ string) ([]*CloudSupportTicketRecord, error) {
	out := make([]*CloudSupportTicketRecord, 0)
	s := strings.ToLower(search)
	for _, t := range m.tickets {
		if t.AccountID != accountID {
			continue
		}
		if status != "" && t.Status != status {
			continue
		}
		if s != "" && !strings.Contains(strings.ToLower(t.Subject), s) && !strings.Contains(strings.ToLower(t.Message), s) {
			continue
		}
		out = append(out, t)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (m *memorySupportRepo) AddMessage(_ context.Context, msg *CloudSupportMessageRecord, updatedAt time.Time) error {
	m.messages[msg.TicketID] = append(m.messages[msg.TicketID], msg)
	if t := m.tickets[msg.TicketID]; t != nil {
		t.UpdatedAt = updatedAt
	}
	return nil
}

func (m *memorySupportRepo) UpdateStatus(_ context.Context, id, accountID string, status CloudSupportStatus, updatedAt time.Time) (*CloudSupportTicketRecord, []*CloudSupportMessageRecord, error) {
	t := m.tickets[id]
	if t == nil || t.AccountID != accountID {
		return nil, nil, nil
	}
	t.Status = status
	t.UpdatedAt = updatedAt
	return t, m.messages[id], nil
}
