package ingress

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"codedock/backend/internal/store"
)

type sqlIngressRepo struct {
	queries *store.Queries
	mu      sync.RWMutex
	// In-memory fallback if db is nil
	memConns map[string]*IngressConnection
	memHosts map[string]*IngressHostname
}

func NewIngressRepository(db *sql.DB) IngressRepository {
	r := &sqlIngressRepo{
		memConns: make(map[string]*IngressConnection),
		memHosts: make(map[string]*IngressHostname),
	}
	if db != nil {
		r.queries = store.New(db)
	}
	return r
}

func nullStringFromPtr(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *s, Valid: true}
}

func ptrFromNullString(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	v := s.String
	return &v
}

func formatNullTime(t sql.NullTime) string {
	if !t.Valid {
		return ""
	}
	return t.Time.UTC().Format(time.RFC3339)
}

func parseNullTime(s string) sql.NullTime {
	if s == "" {
		return sql.NullTime{}
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return sql.NullTime{Time: t, Valid: true}
		}
	}
	return sql.NullTime{}
}

func mapIngressConnection(row store.IngressConnection) *IngressConnection {
	return &IngressConnection{
		ID:                    row.ID,
		ServerID:              row.ServerID,
		CredentialID:          row.CredentialID,
		AccountID:             row.AccountID,
		TunnelID:              ptrFromNullString(row.TunnelID),
		Name:                  row.Name,
		Connector:             row.Connector,
		EdgePort:              int(row.EdgePort),
		ManagedTunnel:         row.ManagedTunnel,
		DefaultForDomains:     row.DefaultForDomains,
		DefaultAccessPolicyID: ptrFromNullString(row.DefaultAccessPolicyID),
		Status:                row.Status,
		Error:                 ptrFromNullString(row.Error),
		CreatedAt:             formatNullTime(row.CreatedAt),
		UpdatedAt:             formatNullTime(row.UpdatedAt),
	}
}

func (r *sqlIngressRepo) ListConnections(ctx context.Context, serverID string) ([]*IngressConnection, error) {
	if r.queries == nil {
		r.mu.RLock()
		defer r.mu.RUnlock()
		res := make([]*IngressConnection, 0)
		for _, c := range r.memConns {
			if serverID == "" || c.ServerID == serverID {
				res = append(res, c)
			}
		}
		return res, nil
	}

	var (
		rows []store.IngressConnection
		err  error
	)
	if serverID != "" {
		rows, err = r.queries.ListIngressConnectionsByServer(ctx, serverID)
	} else {
		rows, err = r.queries.ListAllIngressConnections(ctx)
	}
	if err != nil {
		return nil, err
	}
	result := make([]*IngressConnection, 0, len(rows))
	for _, row := range rows {
		result = append(result, mapIngressConnection(row))
	}
	return result, nil
}

func (r *sqlIngressRepo) GetConnection(ctx context.Context, id string) (*IngressConnection, error) {
	if r.queries == nil {
		r.mu.RLock()
		defer r.mu.RUnlock()
		if conn, ok := r.memConns[id]; ok {
			return conn, nil
		}
		return nil, fmt.Errorf("ingress connection not found: %s", id)
	}

	row, err := r.queries.GetIngressConnectionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return mapIngressConnection(row), nil
}

func (r *sqlIngressRepo) SaveConnection(ctx context.Context, conn *IngressConnection) error {
	if r.queries == nil {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.memConns[conn.ID] = conn
		return nil
	}

	return r.queries.UpsertIngressConnection(ctx, store.UpsertIngressConnectionParams{
		ID:                    conn.ID,
		ServerID:              conn.ServerID,
		CredentialID:          conn.CredentialID,
		AccountID:             conn.AccountID,
		TunnelID:              nullStringFromPtr(conn.TunnelID),
		Name:                  conn.Name,
		Connector:             conn.Connector,
		EdgePort:              int32(conn.EdgePort),
		ManagedTunnel:         conn.ManagedTunnel,
		DefaultForDomains:     conn.DefaultForDomains,
		DefaultAccessPolicyID: nullStringFromPtr(conn.DefaultAccessPolicyID),
		Status:                conn.Status,
		Error:                 nullStringFromPtr(conn.Error),
		CreatedAt:             parseNullTime(conn.CreatedAt),
		UpdatedAt:             parseNullTime(conn.UpdatedAt),
	})
}

func (r *sqlIngressRepo) DeleteConnection(ctx context.Context, id string) error {
	if r.queries == nil {
		r.mu.Lock()
		defer r.mu.Unlock()
		delete(r.memConns, id)
		return nil
	}
	return r.queries.DeleteIngressConnection(ctx, id)
}

func (r *sqlIngressRepo) GetHostname(ctx context.Context, domainID string) (*IngressHostname, error) {
	if r.queries == nil {
		r.mu.RLock()
		defer r.mu.RUnlock()
		if h, ok := r.memHosts[domainID]; ok {
			return h, nil
		}
		return nil, nil
	}

	row, err := r.queries.GetIngressHostnameByDomainID(ctx, sql.NullString{String: domainID, Valid: true})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &IngressHostname{
		ID:             row.ID,
		DomainID:       ptrFromNullString(row.DomainID),
		ConnectionID:   row.ConnectionID,
		Hostname:       row.Hostname,
		AccessPolicyID: ptrFromNullString(row.AccessPolicyID),
		Status:         row.Status,
		Phase:          row.Phase,
		Error:          ptrFromNullString(row.Error),
		UpdatedAt:      formatNullTime(row.UpdatedAt),
	}, nil
}

func (r *sqlIngressRepo) SaveHostname(ctx context.Context, host *IngressHostname) error {
	if r.queries == nil {
		r.mu.Lock()
		defer r.mu.Unlock()
		if host.DomainID != nil {
			r.memHosts[*host.DomainID] = host
		}
		return nil
	}

	if host.UpdatedAt == "" {
		host.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	return r.queries.UpsertIngressHostname(ctx, store.UpsertIngressHostnameParams{
		ID:             host.ID,
		DomainID:       nullStringFromPtr(host.DomainID),
		ConnectionID:   host.ConnectionID,
		Hostname:       host.Hostname,
		AccessPolicyID: nullStringFromPtr(host.AccessPolicyID),
		Status:         host.Status,
		Phase:          host.Phase,
		Error:          nullStringFromPtr(host.Error),
		UpdatedAt:      parseNullTime(host.UpdatedAt),
	})
}

func (r *sqlIngressRepo) DeleteHostname(ctx context.Context, domainID string) error {
	if r.queries == nil {
		r.mu.Lock()
		defer r.mu.Unlock()
		delete(r.memHosts, domainID)
		return nil
	}
	return r.queries.DeleteIngressHostnameByDomainID(ctx, sql.NullString{String: domainID, Valid: true})
}
