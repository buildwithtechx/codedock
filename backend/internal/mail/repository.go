package mail

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
)

type repo struct {
	db      *sql.DB
	queries *store.Queries
	mu      sync.Mutex
	vault   Vault
}

func NewRepository(db *sql.DB, v Vault) Repository {
	if db == nil {
		return &repo{vault: v}
	}
	return &repo{db: db, queries: store.New(db), vault: v}
}

func (r *repo) Create(ctx context.Context, server *MailServer) error {
	if server.ID == "" {
		server.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	server.CreatedAt = now.Format(time.RFC3339)
	server.UpdatedAt = now.Format(time.RFC3339)
	if server.APIToken != "" && r.vault != nil {
		enc, err := r.vault.Encrypt(server.APIToken)
		if err != nil {
			return fmt.Errorf("failed to encrypt mail api token: %w", err)
		}
		server.APIToken = enc
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	err := r.queries.CreateMailServer(ctx, store.CreateMailServerParams{
		ID:             server.ID,
		OrganizationID: server.OrganizationID,
		ServerID:       sql.NullString{String: server.ServerID, Valid: server.ServerID != ""},
		Domain:         server.Domain,
		Hostname:       server.Hostname,
		MaildUrl:       server.MaildURL,
		WebmailUrl:     server.WebmailURL,
		ApiToken:       server.APIToken,
		CreatedAt:      now,
		UpdatedAt:      now,
	})
	if err != nil {
		return fmt.Errorf("failed to create mail server: %w", err)
	}
	server.APIToken = ""
	return nil
}

func mapMailServer(
	id, organizationID string,
	serverID sql.NullString,
	domain, hostname, maildURL, webmailURL, apiToken string,
	createdAt, updatedAt time.Time,
) *MailServer {
	return &MailServer{
		ID:             id,
		OrganizationID: organizationID,
		ServerID:       serverID.String,
		Domain:         domain,
		Hostname:       hostname,
		MaildURL:       maildURL,
		WebmailURL:     webmailURL,
		APIToken:       apiToken,
		CreatedAt:      createdAt.UTC().Format(time.RFC3339),
		UpdatedAt:      updatedAt.UTC().Format(time.RFC3339),
	}
}

func (r *repo) GetByID(ctx context.Context, id string) (*MailServer, error) {
	row, err := r.queries.GetMailServerByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get mail server: %w", err)
	}
	server := mapMailServer(
		row.ID, row.OrganizationID, row.ServerID,
		row.Domain, row.Hostname, row.MaildUrl, row.WebmailUrl, row.ApiToken,
		row.CreatedAt, row.UpdatedAt,
	)
	if server.APIToken != "" && r.vault != nil {
		dec, err := r.vault.Decrypt(server.APIToken)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt mail api token: %w", err)
		}
		server.APIToken = dec
	}
	return server, nil
}

func (r *repo) ListByOrganization(ctx context.Context, orgID string) ([]*MailServer, error) {
	rows, err := r.queries.ListMailServersByOrganization(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to list mail servers: %w", err)
	}
	servers := make([]*MailServer, 0, len(rows))
	for _, row := range rows {
		servers = append(servers, mapMailServer(
			row.ID, row.OrganizationID, row.ServerID,
			row.Domain, row.Hostname, row.MaildUrl, row.WebmailUrl, "",
			row.CreatedAt, row.UpdatedAt,
		))
	}
	return servers, nil
}

func (r *repo) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	affected, err := r.queries.DeleteMailServer(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete mail server: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *repo) GetDefaultOrgID(ctx context.Context, userID string) (string, error) {
	if r.queries == nil {
		return "", nil
	}
	orgID, err := r.queries.GetDefaultOrgIDForUser(ctx, sql.NullString{String: userID, Valid: userID != ""})
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return orgID, nil
}

func (r *repo) HasOrgPermission(ctx context.Context, orgID, userID, role, minPermission string) bool {
	if role == "admin" || role == "owner" {
		return true
	}
	if r.queries == nil {
		return false
	}
	perm, err := r.queries.GetMailOrgMemberPermission(ctx, store.GetMailOrgMemberPermissionParams{
		OrganizationID: orgID,
		UserID:         sql.NullString{String: userID, Valid: userID != ""},
	})
	if err != nil {
		return false
	}
	if minPermission == PermissionAdmin {
		return perm == PermissionAdmin || perm == "owner"
	}
	return perm != ""
}

func (r *repo) LogAction(ctx context.Context, userID, action, resource, ip string, details map[string]string) {
	if r.queries == nil {
		return
	}
	detailsJSON := ""
	if len(details) > 0 {
		if b, err := json.Marshal(details); err == nil {
			detailsJSON = string(b)
		}
	}
	_ = r.queries.InsertMailAuditLog(ctx, store.InsertMailAuditLogParams{
		ID:        uuid.NewString(),
		UserID:    userID,
		Action:    action,
		Resource:  resource,
		IpAddress: ip,
		Details:   detailsJSON,
		CreatedAt: time.Now().UTC(),
	})
}
