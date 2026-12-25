package settings

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"codedock/backend/internal/store"
)

type SettingsRepo struct {
	queries *store.Queries
	vault   Vault
	mu      sync.Mutex
}

func NewSettingsRepo(db *sql.DB, vaults ...Vault) *SettingsRepo {
	var vault Vault
	if len(vaults) > 0 {
		vault = vaults[0]
	}
	return &SettingsRepo{queries: store.New(db), vault: vault}
}

func (r *SettingsRepo) encryptCredential(value string) (string, error) {
	if value == "" || r.vault == nil {
		return value, nil
	}
	if _, err := r.vault.Decrypt(value); err == nil {
		return value, nil
	}
	return r.vault.Encrypt(value)
}

func (r *SettingsRepo) decryptCredentials(cfg *ServerSettings) {
	if r.vault == nil {
		return
	}
	if value, err := r.vault.Decrypt(cfg.CloudflareAPIToken); err == nil {
		cfg.CloudflareAPIToken = value
	}
	if value, err := r.vault.Decrypt(cfg.NamecheapAPIKey); err == nil {
		cfg.NamecheapAPIKey = value
	}
	if value, err := r.vault.Decrypt(cfg.SpaceshipAPIKey); err == nil {
		cfg.SpaceshipAPIKey = value
	}
	if value, err := r.vault.Decrypt(cfg.SpaceshipAPISecret); err == nil {
		cfg.SpaceshipAPISecret = value
	}
}

func (r *SettingsRepo) encryptServerCredentials(cfg *ServerSettings) (cf, ncKey, ssKey, ssSecret string, err error) {
	cf, err = r.encryptCredential(cfg.CloudflareAPIToken)
	if err != nil {
		return "", "", "", "", fmt.Errorf("encrypt Cloudflare API token: %w", err)
	}
	ncKey, err = r.encryptCredential(cfg.NamecheapAPIKey)
	if err != nil {
		return "", "", "", "", fmt.Errorf("encrypt Namecheap API key: %w", err)
	}
	ssKey, err = r.encryptCredential(cfg.SpaceshipAPIKey)
	if err != nil {
		return "", "", "", "", fmt.Errorf("encrypt Spaceship API key: %w", err)
	}
	ssSecret, err = r.encryptCredential(cfg.SpaceshipAPISecret)
	if err != nil {
		return "", "", "", "", fmt.Errorf("encrypt Spaceship API secret: %w", err)
	}
	return cf, ncKey, ssKey, ssSecret, nil
}

func (r *SettingsRepo) GetServerSettings(ctx context.Context) (*ServerSettings, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, err := r.queries.GetServerSettings(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		defaultSettings := &ServerSettings{
			ID:                   DefaultSettingsID,
			RegistrationEnabled:  true,
			DNSValidationEnabled: true,
			CustomDNSResolvers:   DefaultCustomDNSResolvers,
			MCPServerEnabled:     true,
			UpdateCheckCron:      DefaultUpdateCheckCron,
			AutoUpdateEnabled:    false,
			CurrentVersion:       "0.1.0",
			LatestVersion:        "0.1.0",
			UpdatedAt:            time.Now().UTC().Format(time.RFC3339),
			ShowSponsorshipPopup: true,
		}
		params, paramsErr := r.toCreateServerSettingsParams(defaultSettings)
		if paramsErr != nil {
			return nil, paramsErr
		}
		if err := r.queries.CreateServerSettings(ctx, params); err != nil {
			return nil, fmt.Errorf("create default server settings: %w", err)
		}
		return defaultSettings, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get server settings: %w", err)
	}
	cfg := fromServerSettingsRow(row)
	r.decryptCredentials(cfg)
	return cfg, nil
}

func (r *SettingsRepo) UpdateServerSettings(ctx context.Context, cfg *ServerSettings) error {
	if cfg.ID == "" {
		cfg.ID = DefaultSettingsID
	}
	cfg.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	r.mu.Lock()
	defer r.mu.Unlock()
	params, err := r.toUpsertServerSettingsParams(cfg)
	if err != nil {
		return err
	}
	if err := r.queries.UpsertServerSettings(ctx, params); err != nil {
		return fmt.Errorf("failed to update server settings: %w", err)
	}
	return nil
}

func (r *SettingsRepo) ListProjects(ctx context.Context) ([]map[string]any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.queries.ListSettingsProjects(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list projects: %w", err)
	}
	var projects []map[string]any
	for _, row := range rows {
		projects = append(projects, map[string]any{
			"id":        row.ID,
			"name":      row.Name,
			"repoUrl":   row.GitUrl,
			"branch":    row.GitBranch,
			"status":    row.Status,
			"updatedAt": row.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}
	return projects, nil
}

func (r *SettingsRepo) IsNotificationEmailEnabled(ctx context.Context) (bool, error) {
	row, err := r.queries.GetNotificationEmailFlags(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return row.SmtpEnabled || row.ResendEnabled, nil
}
