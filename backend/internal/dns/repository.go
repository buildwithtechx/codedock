package dns

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"codedock/backend/internal/store"

	"github.com/google/uuid"
)

type repo struct {
	queries *store.Queries
	mu      sync.Mutex
}

func NewRepository(db *sql.DB) Repository {
	if db == nil {
		return &repo{}
	}
	return &repo{queries: store.New(db)}
}

func mapDNSRecord(id, domainName, recordType, recordName, recordValue string, ttl int32, createdAt, updatedAt time.Time) *DNSRecord {
	return &DNSRecord{
		ID:          id,
		DomainName:  domainName,
		RecordType:  recordType,
		RecordName:  recordName,
		RecordValue: recordValue,
		TTL:         int(ttl),
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}
}

func (r *repo) Create(ctx context.Context, record *DNSRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if record.ID == "" {
		record.ID = uuid.NewString()
	}
	if record.TTL == 0 {
		record.TTL = 3600
	}
	now := time.Now().UTC()
	record.CreatedAt = now
	record.UpdatedAt = now

	return r.queries.CreateDNSRecord(ctx, store.CreateDNSRecordParams{
		ID:          record.ID,
		DomainName:  record.DomainName,
		RecordType:  record.RecordType,
		RecordName:  record.RecordName,
		RecordValue: record.RecordValue,
		Ttl:         int32(record.TTL),
		CreatedAt:   record.CreatedAt,
		UpdatedAt:   record.UpdatedAt,
	})
}

func (r *repo) GetByID(ctx context.Context, id string) (*DNSRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	row, err := r.queries.GetDNSRecordByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrRecordNotFound
	}
	if err != nil {
		return nil, err
	}
	return mapDNSRecord(row.ID, row.DomainName, row.RecordType, row.RecordName, row.RecordValue, row.Ttl, row.CreatedAt, row.UpdatedAt), nil
}

func (r *repo) ListByDomain(ctx context.Context, domainName string) ([]*DNSRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if domainName == "" {
		rows, err := r.queries.ListAllDNSRecords(ctx)
		if err != nil {
			return nil, err
		}
		list := make([]*DNSRecord, 0, len(rows))
		for _, row := range rows {
			list = append(list, mapDNSRecord(row.ID, row.DomainName, row.RecordType, row.RecordName, row.RecordValue, row.Ttl, row.CreatedAt, row.UpdatedAt))
		}
		return list, nil
	}

	rows, err := r.queries.ListDNSRecordsByDomain(ctx, domainName)
	if err != nil {
		return nil, err
	}
	list := make([]*DNSRecord, 0, len(rows))
	for _, row := range rows {
		list = append(list, mapDNSRecord(row.ID, row.DomainName, row.RecordType, row.RecordName, row.RecordValue, row.Ttl, row.CreatedAt, row.UpdatedAt))
	}
	return list, nil
}

func (r *repo) Update(ctx context.Context, record *DNSRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	record.UpdatedAt = time.Now().UTC()
	return r.queries.UpdateDNSRecord(ctx, store.UpdateDNSRecordParams{
		RecordType:  record.RecordType,
		RecordName:  record.RecordName,
		RecordValue: record.RecordValue,
		Ttl:         int32(record.TTL),
		UpdatedAt:   record.UpdatedAt,
		ID:          record.ID,
	})
}

func (r *repo) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.queries.DeleteDNSRecord(ctx, id)
}

func (r *repo) LogAction(ctx context.Context, userID, action, resource, ipAddress string, details any) {
	if r.queries == nil {
		return
	}
	detailsJSON, _ := json.Marshal(details)
	_ = r.queries.CreateDNSAuditLog(ctx, store.CreateDNSAuditLogParams{
		ID:        uuid.NewString(),
		UserID:    userID,
		Action:    action,
		Resource:  resource,
		IpAddress: ipAddress,
		Details:   string(detailsJSON),
		CreatedAt: time.Now().UTC(),
	})
}
