package autoscaling

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
)

type autoscalingRepo struct {
	q *store.Queries
}

func NewAutoscalingRepository(db *sql.DB) AutoscalingRepository {
	return &autoscalingRepo{q: store.New(db)}
}

func toAutoscalingPolicy(row store.AutoscalingPolicy) *AutoscalingPolicy {
	return &AutoscalingPolicy{
		Supported:       true,
		ServiceID:       row.ServiceID,
		Enabled:         row.Enabled,
		MinReplicas:     int(row.MinReplicas),
		MaxReplicas:     int(row.MaxReplicas),
		ScaleUpCPU:      row.ScaleUpCpu,
		ScaleDownCPU:    row.ScaleDownCpu,
		CooldownSeconds: int(row.CooldownSeconds),
		LastCPU:         row.LastCpu,
		LastDecision:    row.LastDecision,
		LastEvaluatedAt: row.LastEvaluatedAt,
		LastScaledAt:    row.LastScaledAt,
		UpdatedAt:       row.UpdatedAt,
	}
}

func (r *autoscalingRepo) GetByServiceID(ctx context.Context, serviceID string) (*AutoscalingPolicy, error) {
	row, err := r.q.GetAutoscalingPolicyByServiceID(ctx, serviceID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toAutoscalingPolicy(row), nil
}

func (r *autoscalingRepo) Upsert(ctx context.Context, p *AutoscalingPolicy) error {
	return r.q.UpsertAutoscalingPolicy(ctx, store.UpsertAutoscalingPolicyParams{
		ServiceID:       p.ServiceID,
		Enabled:         p.Enabled,
		MinReplicas:     int32(p.MinReplicas),
		MaxReplicas:     int32(p.MaxReplicas),
		ScaleUpCpu:      p.ScaleUpCPU,
		ScaleDownCpu:    p.ScaleDownCPU,
		CooldownSeconds: int32(p.CooldownSeconds),
		LastCpu:         p.LastCPU,
		LastDecision:    p.LastDecision,
	})
}

type serverlessRepo struct {
	q *store.Queries
}

func NewServerlessRepository(db *sql.DB) ServerlessRepository {
	return &serverlessRepo{q: store.New(db)}
}

func (r *serverlessRepo) SaveCode(ctx context.Context, serviceID, runtime, codeContent string) (*ServerlessFunctionCode, error) {
	existing, err := r.GetCodeByServiceID(ctx, serviceID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	now := time.Now()
	if existing != nil {
		err := r.q.UpdateServerlessFunctionCode(ctx, store.UpdateServerlessFunctionCodeParams{
			Runtime:     runtime,
			CodeContent: codeContent,
			UpdatedAt:   now,
			ServiceID:   serviceID,
		})
		if err != nil {
			return nil, err
		}
		existing.Runtime = runtime
		existing.CodeContent = codeContent
		existing.UpdatedAt = now
		return existing, nil
	}

	id := uuid.New().String()
	err = r.q.CreateServerlessFunctionCode(ctx, store.CreateServerlessFunctionCodeParams{
		ID:          id,
		ServiceID:   serviceID,
		Runtime:     runtime,
		CodeContent: codeContent,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		return nil, err
	}

	return &ServerlessFunctionCode{
		ID:          id,
		ServiceID:   serviceID,
		Runtime:     runtime,
		CodeContent: codeContent,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (r *serverlessRepo) GetCodeByServiceID(ctx context.Context, serviceID string) (*ServerlessFunctionCode, error) {
	row, err := r.q.GetServerlessFunctionCodeByServiceID(ctx, serviceID)
	if err != nil {
		return nil, err
	}
	return &ServerlessFunctionCode{
		ID:          row.ID,
		ServiceID:   row.ServiceID,
		Runtime:     row.Runtime,
		CodeContent: row.CodeContent,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}
