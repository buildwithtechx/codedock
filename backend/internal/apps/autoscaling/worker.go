package autoscaling

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"codedock/backend/internal/store"
)

type WorkerAutoscalingRepo struct {
	q *store.Queries
}

func NewWorkerAutoscalingRepo(db *sql.DB) *WorkerAutoscalingRepo {
	return &WorkerAutoscalingRepo{q: store.New(db)}
}

func (r *WorkerAutoscalingRepo) Get(ctx context.Context, id string) (*AutoscalingPolicy, error) {
	row, err := r.q.GetAutoscalingPolicyByServiceID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return DefaultAutoscalingPolicy(id), nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan autoscaling policy: %w", err)
	}
	return toAutoscalingPolicy(row), nil
}

func (r *WorkerAutoscalingRepo) Save(ctx context.Context, p *AutoscalingPolicy) error {
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	err := r.q.SaveAutoscalingPolicy(ctx, store.SaveAutoscalingPolicyParams{
		ServiceID:       p.ServiceID,
		Enabled:         p.Enabled,
		MinReplicas:     int32(p.MinReplicas),
		MaxReplicas:     int32(p.MaxReplicas),
		ScaleUpCpu:      p.ScaleUpCPU,
		ScaleDownCpu:    p.ScaleDownCPU,
		CooldownSeconds: int32(p.CooldownSeconds),
		UpdatedAt:       p.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("save autoscaling policy: %w", err)
	}
	return nil
}

func (r *WorkerAutoscalingRepo) ListEnabled(ctx context.Context) ([]*AutoscalingPolicy, error) {
	rows, err := r.q.ListEnabledAutoscalingPolicies(ctx)
	if err != nil {
		return nil, fmt.Errorf("list enabled autoscaling policies: %w", err)
	}
	list := make([]*AutoscalingPolicy, 0, len(rows))
	for _, row := range rows {
		list = append(list, toAutoscalingPolicy(row))
	}
	return list, nil
}

func (r *WorkerAutoscalingRepo) Observe(ctx context.Context, p *AutoscalingPolicy, cpu float64, decision string, scaled bool) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	err := r.q.ObserveAutoscalingPolicy(ctx, store.ObserveAutoscalingPolicyParams{
		LastCpu:         cpu,
		LastDecision:    decision,
		LastEvaluatedAt: now,
		Column4:         scaled,
		ServiceID:       p.ServiceID,
	})
	if err != nil {
		return fmt.Errorf("record autoscaling decision: %w", err)
	}
	return nil
}

func (r *WorkerAutoscalingRepo) SetReplicas(ctx context.Context, p *AutoscalingPolicy, from, to int) (bool, error) {
	count, err := r.q.ReserveAutoscalingReplicas(ctx, store.ReserveAutoscalingReplicasParams{
		Replicas:    int32(to),
		UpdatedAt:   time.Now().UTC(),
		ID:          p.ServiceID,
		Replicas_2:  int32(from),
		UpdatedAt_2: p.UpdatedAt,
	})
	if err != nil {
		return false, fmt.Errorf("reserve autoscaling replicas: %w", err)
	}
	return count == 1, nil
}

func (r *WorkerAutoscalingRepo) RollbackReplicas(ctx context.Context, id string, from, to int) error {
	err := r.q.RollbackAutoscalingReplicas(ctx, store.RollbackAutoscalingReplicasParams{
		Replicas:   int32(to),
		ID:         id,
		Replicas_2: int32(from),
	})
	if err != nil {
		return fmt.Errorf("rollback autoscaling replicas: %w", err)
	}
	return nil
}
