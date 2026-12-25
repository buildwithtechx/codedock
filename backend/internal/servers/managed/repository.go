package managed

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"codedock/backend/internal/store"
)

const (
	defaultManagedMaxServers  = 5
	defaultManagedMaxMemoryGB = 32
	serverStatusProvisioning  = "provisioning"
)

type postgresManagedRepository struct {
	queries *store.Queries
	vault   Vault
}

func NewManagedRepository(db *sql.DB, vault Vault) ManagedRepository {
	return &postgresManagedRepository{queries: store.New(db), vault: vault}
}

func formatManagedTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func (r *postgresManagedRepository) CreateCredential(ctx context.Context, credential *ManagedCredential) error {
	token, err := r.encryptSecret(credential.Token)
	if err != nil {
		return fmt.Errorf("failed to encrypt provider token: %w", err)
	}
	err = r.queries.CreateManagedCredential(ctx, store.CreateManagedCredentialParams{
		ID:             credential.ID,
		OrganizationID: credential.OrganizationID,
		Provider:       string(credential.Provider),
		Label:          credential.Label,
		EncryptedToken: token,
	})
	if err != nil {
		return fmt.Errorf("failed to create managed credential: %w", err)
	}
	return nil
}

func (r *postgresManagedRepository) GetCredential(ctx context.Context, id string) (*ManagedCredential, error) {
	row, err := r.queries.GetManagedCredentialByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan managed credential: %w", err)
	}
	token := row.EncryptedToken
	if token != "" && r.vault != nil {
		if plain, decErr := r.vault.Decrypt(token); decErr == nil {
			token = plain
		}
	}
	return &ManagedCredential{
		ID:             row.ID,
		OrganizationID: row.OrganizationID,
		Provider:       ManagedProvider(row.Provider),
		Label:          row.Label,
		Token:          token,
		CreatedAt:      formatManagedTime(row.CreatedAt),
		UpdatedAt:      formatManagedTime(row.UpdatedAt),
	}, nil
}

func (r *postgresManagedRepository) ListCredentialsByOrg(ctx context.Context, orgID string) ([]*ManagedCredential, error) {
	rows, err := r.queries.ListManagedCredentialsByOrg(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to list managed credentials: %w", err)
	}
	credentials := make([]*ManagedCredential, 0, len(rows))
	for _, row := range rows {
		credentials = append(credentials, &ManagedCredential{
			ID:             row.ID,
			OrganizationID: row.OrganizationID,
			Provider:       ManagedProvider(row.Provider),
			Label:          row.Label,
			Token:          "",
			CreatedAt:      formatManagedTime(row.CreatedAt),
			UpdatedAt:      formatManagedTime(row.UpdatedAt),
		})
	}
	return credentials, nil
}

func (r *postgresManagedRepository) DeleteCredential(ctx context.Context, id string) error {
	linked, err := r.queries.CountManagedServersByCredential(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to check credential usage: %w", err)
	}
	if linked > 0 {
		return fmt.Errorf("credential still backs %d managed server(s)", linked)
	}
	if err := r.queries.DeleteManagedCredential(ctx, id); err != nil {
		return fmt.Errorf("failed to delete managed credential: %w", err)
	}
	return nil
}

func (r *postgresManagedRepository) GetQuota(ctx context.Context, orgID string) (*ManagedQuota, error) {
	quota := &ManagedQuota{
		OrganizationID: orgID,
		MaxServers:     defaultManagedMaxServers,
		MaxMemoryGB:    defaultManagedMaxMemoryGB,
	}
	row, err := r.queries.GetManagedQuotaByOrg(ctx, orgID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return quota, nil
		}
		return nil, fmt.Errorf("failed to load managed quota: %w", err)
	}
	quota.MaxServers = int(row.MaxServers)
	quota.MaxMemoryGB = int(row.MaxMemoryGb)
	quota.UpdatedAt = formatManagedTime(row.UpdatedAt)
	return quota, nil
}

func (r *postgresManagedRepository) SetQuota(ctx context.Context, quota *ManagedQuota) error {
	err := r.queries.UpsertManagedQuota(ctx, store.UpsertManagedQuotaParams{
		OrganizationID: quota.OrganizationID,
		MaxServers:     int32(quota.MaxServers),
		MaxMemoryGb:    int32(quota.MaxMemoryGB),
	})
	if err != nil {
		return fmt.Errorf("failed to save managed quota: %w", err)
	}
	return nil
}

func (r *postgresManagedRepository) SaveLink(ctx context.Context, link *ManagedServerLink) error {
	err := r.queries.UpsertManagedServerLink(ctx, store.UpsertManagedServerLinkParams{
		ServerID:       link.ServerID,
		OrganizationID: link.OrganizationID,
		CredentialID:   link.CredentialID,
		SshKeyName:     link.SSHKeyName,
	})
	if err != nil {
		return fmt.Errorf("failed to save managed server link: %w", err)
	}
	return nil
}

func (r *postgresManagedRepository) GetLink(ctx context.Context, serverID string) (*ManagedServerLink, error) {
	row, err := r.queries.GetManagedServerLink(ctx, serverID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to load managed server link: %w", err)
	}
	return &ManagedServerLink{
		ServerID:       row.ServerID,
		OrganizationID: row.OrganizationID,
		CredentialID:   row.CredentialID,
		SSHKeyName:     row.SshKeyName,
		CreatedAt:      formatManagedTime(row.CreatedAt),
		UpdatedAt:      formatManagedTime(row.UpdatedAt),
	}, nil
}

func (r *postgresManagedRepository) DeleteLink(ctx context.Context, serverID string) error {
	if err := r.queries.DeleteManagedServerLink(ctx, serverID); err != nil {
		return fmt.Errorf("failed to delete managed server link: %w", err)
	}
	return nil
}

func (r *postgresManagedRepository) ListOrgServerIDs(ctx context.Context, orgID string) ([]string, error) {
	ids, err := r.queries.ListManagedServerIDsByOrg(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to list managed servers: %w", err)
	}
	return ids, nil
}

func (r *postgresManagedRepository) ListProvisioningServerIDs(ctx context.Context) ([]string, error) {
	ids, err := r.queries.ListManagedProvisioningServerIDs(ctx, serverStatusProvisioning)
	if err != nil {
		return nil, fmt.Errorf("failed to list provisioning servers: %w", err)
	}
	return ids, nil
}

func (r *postgresManagedRepository) encryptSecret(value string) (string, error) {
	if value == "" || r.vault == nil {
		return value, nil
	}
	if _, err := r.vault.Decrypt(value); err == nil {
		return value, nil
	}
	return r.vault.Encrypt(value)
}
