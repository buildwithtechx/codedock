package webhooks

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
)

type Repo struct {
	mu sync.RWMutex
	q  *store.Queries
}

func NewRepository(db *sql.DB) *Repo {
	return &Repo{q: store.New(db)}
}

func (r *Repo) CreateWebhook(ctx context.Context, w *Webhook) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if w.ID == "" {
		w.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	w.CreatedAt = now
	w.UpdatedAt = now
	return r.q.CreateServiceWebhook(ctx, store.CreateServiceWebhookParams{
		ID:        w.ID,
		ServiceID: w.ServiceID,
		Url:       w.URL,
		Secret:    w.Secret,
		Events:    w.Events,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	})
}

func (r *Repo) ListWebhooksByService(ctx context.Context, serviceID string) ([]*Webhook, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rows, err := r.q.ListServiceWebhooksByService(ctx, serviceID)
	if err != nil {
		return nil, err
	}
	list := make([]*Webhook, 0, len(rows))
	for _, row := range rows {
		list = append(list, &Webhook{
			ID:        row.ID,
			ServiceID: row.ServiceID,
			URL:       row.Url,
			Secret:    row.Secret,
			Events:    row.Events,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
		})
	}
	return list, nil
}

func (r *Repo) DeleteWebhook(ctx context.Context, id, serviceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.q.DeleteServiceWebhook(ctx, store.DeleteServiceWebhookParams{
		ID:        id,
		ServiceID: serviceID,
	})
}

func (r *Repo) CreateLogDrain(ctx context.Context, d *LogDrain) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if d.ID == "" {
		d.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	d.CreatedAt = now
	d.UpdatedAt = now
	if d.ProjectID == "" {
		if projectID, err := r.q.GetAppServiceProjectID(ctx, d.ServiceID); err == nil {
			d.ProjectID = projectID
		}
	}
	return r.q.CreateLogDrain(ctx, store.CreateLogDrainParams{
		ID:          d.ID,
		ProjectID:   d.ProjectID,
		ServiceID:   d.ServiceID,
		DrainType:   string(d.DrainType),
		EndpointUrl: d.EndpointURL,
		AuthToken:   sql.NullString{String: d.APIKey, Valid: true},
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	})
}

func (r *Repo) ListLogDrainsByService(ctx context.Context, serviceID string) ([]*LogDrain, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rows, err := r.q.ListLogDrainsByService(ctx, serviceID)
	if err != nil {
		return nil, err
	}
	list := make([]*LogDrain, 0, len(rows))
	for _, row := range rows {
		list = append(list, &LogDrain{
			ID:          row.ID,
			ProjectID:   row.ProjectID,
			ServiceID:   row.ServiceID,
			DrainType:   DrainType(row.DrainType),
			EndpointURL: row.EndpointUrl,
			APIKey:      row.ApiKey,
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
		})
	}
	return list, nil
}

func (r *Repo) DeleteLogDrain(ctx context.Context, id, serviceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.q.DeleteLogDrain(ctx, store.DeleteLogDrainParams{
		ID:        id,
		ServiceID: serviceID,
	})
}
