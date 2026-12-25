package deploy

import (
	appsmod "codedock/backend/internal/apps"
	deploymentsmod "codedock/backend/internal/deployments"
	"codedock/backend/internal/monitoring/observability"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type scalingTestApps struct{ app *appsmod.AppService }

func (s scalingTestApps) ListAll(context.Context, string) ([]*appsmod.AppService, error) {
	return []*appsmod.AppService{s.app}, nil
}

type scalingTestMetrics struct {
	cpu   float64
	calls int
}

func (s *scalingTestMetrics) GetHealth(context.Context, string) (*observability.ContainerHealth, error) {
	s.calls++
	return &observability.ContainerHealth{CPUUsagePercentage: s.cpu}, nil
}

type scalingTestStore struct {
	policies         []*appsmod.AutoscalingPolicy
	reserved         bool
	from, to         int
	rolledBack       bool
	rollbackCanceled bool
	decision         string
}

func (s *scalingTestStore) ListEnabled(context.Context) ([]*appsmod.AutoscalingPolicy, error) {
	return s.policies, nil
}
func (s *scalingTestStore) Observe(_ context.Context, _ *appsmod.AutoscalingPolicy, _ float64, reason string, _ bool) error {
	s.decision = reason
	return nil
}
func (s *scalingTestStore) SetReplicas(_ context.Context, _ *appsmod.AutoscalingPolicy, from, to int) (bool, error) {
	s.from = from
	s.to = to
	return s.reserved, nil
}
func (s *scalingTestStore) RollbackReplicas(ctx context.Context, _ string, _, _ int) error {
	s.rollbackCanceled = ctx.Err() != nil
	s.rolledBack = true
	return nil
}

type scalingTestDeployments struct {
	failure  bool
	cancel   context.CancelFunc
	executed bool
}

func (s *scalingTestDeployments) CreateDeployment(_ context.Context, d *deploymentsmod.Deployment) (*deploymentsmod.Deployment, error) {
	if s.cancel != nil {
		s.cancel()
	}
	if s.failure {
		return nil, errors.New("queue unavailable")
	}
	d.ID = "deployment"
	return d, nil
}
func (s *scalingTestDeployments) ExecuteDeploymentAsync(*deploymentsmod.Deployment) {
	s.executed = true
}

func TestAutoscalingOptInLimitsAndCooldown(t *testing.T) {
	now := time.Now()
	for _, test := range []struct {
		name    string
		enabled bool
		current int
		cpu     float64
		last    string
		want    int
	}{
		{"disabled", false, 2, 99, "", 2}, {"scale up", true, 2, 99, "", 3}, {"scale down", true, 2, 0, "", 1},
		{"max", true, 5, 99, "", 5}, {"min", true, 1, 0, "", 1}, {"minimum reconciliation", true, 0, 50, "", 1},
		{"cooldown", true, 2, 99, now.Format(time.RFC3339Nano), 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := appsmod.DefaultAutoscalingPolicy("app")
			p.Enabled = test.enabled
			p.LastScaledAt = test.last
			target, _ := scalingTarget(p, test.current, test.cpu, now)
			if target != test.want {
				t.Fatalf("target %d, want %d", target, test.want)
			}
		})
	}

}
func TestAutoscalingReservationAndFailedQueue(t *testing.T) {
	for _, failure := range []bool{false, true} {
		policy := appsmod.DefaultAutoscalingPolicy("app")
		policy.Enabled = true
		store := &scalingTestStore{policies: []*appsmod.AutoscalingPolicy{policy}, reserved: true}
		deployments := &scalingTestDeployments{failure: failure}
		app := &appsmod.AppService{ID: "app", Status: appsmod.AppServiceStatusRunning, ContainerID: "container", Replicas: 2}
		worker := NewAutoscalerWorker(scalingTestApps{app}, &scalingTestMetrics{cpu: 95}, deployments, store)
		worker.checkAndScale(context.Background())
		if store.from != 2 || store.to != 3 {
			t.Fatal("unexpected reservation")
		}
		if failure && (!store.rolledBack || deployments.executed || !strings.Contains(store.decision, "failed")) {
			t.Fatal("failed queue changed replicas or hid its failure")
		}
		if !failure && (!deployments.executed || !strings.Contains(store.decision, "deployment")) {
			t.Fatal("successful scaling was not observable")
		}
	}
}

func TestAutoscalingCanceledCreationRecoversWithFreshContext(t *testing.T) {
	policy := appsmod.DefaultAutoscalingPolicy("app")
	policy.Enabled = true
	store := &scalingTestStore{policies: []*appsmod.AutoscalingPolicy{policy}, reserved: true}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	deployments := &scalingTestDeployments{failure: true, cancel: cancel}
	app := &appsmod.AppService{ID: "app", Status: appsmod.AppServiceStatusRunning, ContainerID: "container", Replicas: 2}
	worker := NewAutoscalerWorker(scalingTestApps{app}, &scalingTestMetrics{cpu: 95}, deployments, store)
	worker.checkAndScale(ctx)
	if !store.rolledBack || store.rollbackCanceled || !strings.Contains(store.decision, "failed") {
		t.Fatal("canceled creation prevented rollback or decision recording")
	}
}
