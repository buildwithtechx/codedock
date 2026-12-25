package support

import (
	"context"
	"strings"
	"time"
)

type memorySupportRepo struct {
	tickets  map[string]*CloudSupportTicketRecord
	messages map[string][]*CloudSupportMessageRecord
	blocks   map[string]SupportBlock
}

func newMemorySupportRepo() *memorySupportRepo {
	return &memorySupportRepo{
		tickets:  make(map[string]*CloudSupportTicketRecord),
		messages: make(map[string][]*CloudSupportMessageRecord),
		blocks:   make(map[string]SupportBlock),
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

func (m *memorySupportRepo) ClaimPendingMessages(_ context.Context, maxAttempts int32, _ time.Time, _ time.Time, limit int32, leaseID string) ([]*CloudSupportMessageRecord, error) {
	out := make([]*CloudSupportMessageRecord, 0)
	for _, msgs := range m.messages {
		for _, msg := range msgs {
			if msg.Delivered != nil || int32(msg.Attempts) >= maxAttempts || msg.LeaseID != "" {
				continue
			}
			msg.LeaseID = leaseID
			msg.Attempts++
			out = append(out, msg)
			if int32(len(out)) >= limit {
				return out, nil
			}
		}
	}
	return out, nil
}

func (m *memorySupportRepo) MarkMessageDelivered(_ context.Context, id, leaseID string, deliveredAt time.Time) error {
	for _, msgs := range m.messages {
		for _, msg := range msgs {
			if msg.ID == id && msg.LeaseID == leaseID {
				t := deliveredAt
				msg.Delivered = &t
				msg.LeaseID = ""
				msg.LastError = ""
			}
		}
	}
	return nil
}

func (m *memorySupportRepo) MarkMessageFailed(_ context.Context, id, leaseID, lastError string, _ time.Time) error {
	for _, msgs := range m.messages {
		for _, msg := range msgs {
			if msg.ID == id && msg.LeaseID == leaseID {
				msg.LeaseID = ""
				msg.LastError = lastError
			}
		}
	}
	return nil
}

func (m *memorySupportRepo) IsBlocked(_ context.Context, email, ip string) (bool, error) {
	for _, key := range blockLookupKeys(email, ip) {
		if _, ok := m.blocks[key]; ok {
			return true, nil
		}
	}
	return false, nil
}

func (m *memorySupportRepo) UpsertBlock(_ context.Context, block SupportBlock) error {
	m.blocks[block.Key] = block
	return nil
}

func (m *memorySupportRepo) DeleteBlock(_ context.Context, key string) (bool, error) {
	if _, ok := m.blocks[key]; !ok {
		return false, nil
	}
	delete(m.blocks, key)
	return true, nil
}

func (m *memorySupportRepo) ListBlocks(_ context.Context) ([]SupportBlock, error) {
	out := make([]SupportBlock, 0, len(m.blocks))
	for _, b := range m.blocks {
		out = append(out, b)
	}
	return out, nil
}
