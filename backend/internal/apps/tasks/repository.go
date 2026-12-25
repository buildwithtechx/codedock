package tasks

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
	"codedock/backend/internal/utils"
)

type ScheduledTaskRepo struct {
	q  *store.Queries
	mu sync.Mutex
}

func NewScheduledTaskRepo(db *sql.DB) *ScheduledTaskRepo {
	return &ScheduledTaskRepo{q: store.New(db)}
}

func toScheduledTask(row store.GetScheduledTaskByIDRow) ScheduledTask {
	t := ScheduledTask{
		ID:         row.ID,
		ServiceID:  row.ServiceID.String,
		Name:       row.Name,
		Schedule:   row.Schedule,
		Command:    row.Command,
		Status:     row.Status,
		LastOutput: row.LastOutput,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}
	if row.LastRunAt.Valid {
		t.LastRunAt = row.LastRunAt.Time
	}
	return t
}

func (r *ScheduledTaskRepo) Create(ctx context.Context, j *ScheduledTask) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if j.ID == "" {
		j.ID = uuid.NewString()
	}
	now := time.Now()
	j.CreatedAt = now
	j.UpdatedAt = now
	if j.Status == "" {
		j.Status = "active"
	}
	return r.q.CreateScheduledTask(ctx, store.CreateScheduledTaskParams{
		ID:         j.ID,
		ServiceID:  sql.NullString{String: j.ServiceID, Valid: j.ServiceID != ""},
		Name:       j.Name,
		Schedule:   j.Schedule,
		Command:    j.Command,
		Status:     j.Status,
		LastRunAt:  sql.NullTime{Time: j.LastRunAt, Valid: !j.LastRunAt.IsZero()},
		LastOutput: j.LastOutput,
		CreatedAt:  j.CreatedAt,
		UpdatedAt:  j.UpdatedAt,
	})
}

func (r *ScheduledTaskRepo) GetByID(ctx context.Context, id string) (*ScheduledTask, error) {
	row, err := r.q.GetScheduledTaskByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, utils.NewNotFoundError("Entity", id)
	}
	if err != nil {
		return nil, err
	}
	j := toScheduledTask(row)
	return &j, nil
}

func (r *ScheduledTaskRepo) ListAll(ctx context.Context) ([]ScheduledTask, error) {
	rows, err := r.q.ListScheduledTasks(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ScheduledTask, 0, len(rows))
	for _, row := range rows {
		out = append(out, toScheduledTask(store.GetScheduledTaskByIDRow(row)))
	}
	return out, nil
}

func (r *ScheduledTaskRepo) ListByProject(ctx context.Context, projectID string) ([]ScheduledTask, error) {
	if projectID == "" {
		return r.ListAll(ctx)
	}
	rows, err := r.q.ListScheduledTasksByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	out := make([]ScheduledTask, 0, len(rows))
	for _, row := range rows {
		out = append(out, toScheduledTask(store.GetScheduledTaskByIDRow(row)))
	}
	return out, nil
}

func (r *ScheduledTaskRepo) ListByService(ctx context.Context, serviceID string) ([]ScheduledTask, error) {
	rows, err := r.q.ListScheduledTasksByService(ctx, sql.NullString{String: serviceID, Valid: true})
	if err != nil {
		return nil, err
	}
	out := make([]ScheduledTask, 0, len(rows))
	for _, row := range rows {
		out = append(out, toScheduledTask(store.GetScheduledTaskByIDRow(row)))
	}
	return out, nil
}

func (r *ScheduledTaskRepo) Update(ctx context.Context, j *ScheduledTask) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	j.UpdatedAt = time.Now()
	return r.q.UpdateScheduledTask(ctx, store.UpdateScheduledTaskParams{
		ServiceID:  sql.NullString{String: j.ServiceID, Valid: j.ServiceID != ""},
		Name:       j.Name,
		Schedule:   j.Schedule,
		Command:    j.Command,
		Status:     j.Status,
		LastRunAt:  sql.NullTime{Time: j.LastRunAt, Valid: !j.LastRunAt.IsZero()},
		LastOutput: j.LastOutput,
		UpdatedAt:  j.UpdatedAt,
		ID:         j.ID,
	})
}

func (r *ScheduledTaskRepo) Delete(ctx context.Context, id string) error {
	return r.q.DeleteScheduledTask(ctx, id)
}

func (r *ScheduledTaskRepo) UpdateStatus(ctx context.Context, id string, status ScheduledTaskStatus, lastRunAt *time.Time, output string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	var lastRun sql.NullTime
	if lastRunAt != nil {
		lastRun = sql.NullTime{Time: *lastRunAt, Valid: true}
	}
	return r.q.UpdateScheduledTaskStatus(ctx, store.UpdateScheduledTaskStatusParams{
		Status:     string(status),
		LastRunAt:  lastRun,
		LastOutput: output,
		UpdatedAt:  time.Now(),
		ID:         id,
	})
}
