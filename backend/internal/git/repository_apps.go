package git

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"codedock/backend/internal/store"

	"github.com/google/uuid"
)

type gitAppRepo struct {
	queries *store.Queries
	vault   Encryptor
}

func NewGitAppRepository(db *sql.DB, vault Encryptor) GitAppRepository {
	return &gitAppRepo{queries: store.New(db), vault: vault}
}

func maskSecret(s string) string {
	if s != "" {
		return "********"
	}
	return ""
}

func (r *gitAppRepo) ListGithubApps(ctx context.Context) ([]GithubApp, error) {
	rows, err := r.queries.ListGithubApps(ctx)
	if err != nil {
		return nil, err
	}
	apps := make([]GithubApp, 0, len(rows))
	for _, row := range rows {
		apps = append(apps, GithubApp{
			ID:             row.ID,
			Name:           row.Name,
			AppID:          row.AppID,
			InstallationID: row.InstallationID,
			ClientID:       row.ClientID,
			ClientSecret:   maskSecret(row.ClientSecret),
			WebhookSecret:  maskSecret(row.WebhookSecret),
			PrivateKey:     maskSecret(row.PrivateKey),
			IsPublic:       row.IsPublic,
			CreatedAt:      row.CreatedAt,
			UpdatedAt:      row.UpdatedAt,
		})
	}
	return apps, nil
}

func (r *gitAppRepo) GetGithubApp(ctx context.Context, id string) (*GithubApp, error) {
	row, err := r.queries.GetGithubAppByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAppNotFound
		}
		return nil, err
	}
	return &GithubApp{
		ID:             row.ID,
		Name:           row.Name,
		AppID:          row.AppID,
		InstallationID: row.InstallationID,
		ClientID:       row.ClientID,
		ClientSecret:   maskSecret(row.ClientSecret),
		WebhookSecret:  maskSecret(row.WebhookSecret),
		PrivateKey:     maskSecret(row.PrivateKey),
		IsPublic:       row.IsPublic,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}, nil
}

func (r *gitAppRepo) SaveGithubApp(ctx context.Context, app *GithubApp) error {
	if app.ID == "" {
		app.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	if app.CreatedAt.IsZero() {
		app.CreatedAt = now
	}
	app.UpdatedAt = now

	return r.queries.UpsertGithubApp(ctx, store.UpsertGithubAppParams{
		ID:             app.ID,
		Name:           app.Name,
		AppID:          app.AppID,
		InstallationID: app.InstallationID,
		ClientID:       app.ClientID,
		ClientSecret:   app.ClientSecret,
		WebhookSecret:  app.WebhookSecret,
		PrivateKey:     app.PrivateKey,
		IsPublic:       app.IsPublic,
		CreatedAt:      app.CreatedAt,
		UpdatedAt:      app.UpdatedAt,
	})
}

func (r *gitAppRepo) DeleteGithubApp(ctx context.Context, id string) error {
	return r.queries.DeleteGithubApp(ctx, id)
}
