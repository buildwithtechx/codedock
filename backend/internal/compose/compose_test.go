package compose

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

type stackTestStore struct {
	ComposeStackStore
	stack    *ComposeStack
	saved    bool
	claimed  int
	finished chan string
}

func (s *stackTestStore) Get(context.Context, string, string) (*ComposeStack, error) {
	return s.stack, nil
}
func (s *stackTestStore) Save(context.Context, *ComposeStack, int) error {
	s.saved = true
	return nil
}
func (s *stackTestStore) Claim(_ context.Context, _ string, _ string, revision int) error {
	s.claimed = revision
	return nil
}
func (s *stackTestStore) Observe(_ context.Context, _ string, status, _ string, _ string) error {
	if status == "FAILED" || status == "INTERRUPTED" {
		s.finished <- status
	}
	return nil
}
func (s *stackTestStore) ObserveRevision(_ context.Context, _ string, _ int, status, _ string, _ string) error {
	if status == "FAILED" || status == "INTERRUPTED" {
		s.finished <- status
	}
	return nil
}

type stackTestRuntime struct{ cancel bool }

func (r *stackTestRuntime) Canonical(context.Context, string, string, map[string]string) (string, error) {
	return `{"services":{"web":{"image":"nginx"}}}`, nil
}
func (r *stackTestRuntime) ValidatePorts(context.Context, string, string) error { return nil }
func (r *stackTestRuntime) Results(context.Context, string) ([]ComposeServiceResult, error) {
	return []ComposeServiceResult{{Name: "web", ContainerID: "previous", State: "running", Health: "healthy"}}, nil
}
func (r *stackTestRuntime) Apply(ctx context.Context, _ *ComposeStack, progress func(string) error) error {
	if err := progress("BUILDING"); err != nil {
		return err
	}
	if r.cancel {
		<-ctx.Done()
		return ctx.Err()
	}
	return fmt.Errorf("build failed; previous workload preserved")
}

func TestStackSaveRequiresExactReviewedConfiguration(t *testing.T) {
	store := &stackTestStore{}
	service := NewComposeStackService(store, &stackTestRuntime{})
	request := ComposeStackRequest{ID: "ca5a0f00-5733-4bc4-8e8c-a1b9a2f03a5a", Name: "Stack", EnvironmentID: "environment", Content: "services: {}"}
	review, err := service.Review(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	request.Digest = review.Digest
	request.EnvironmentID = "other"
	if _, err := service.Save(context.Background(), "project", request); err == nil || store.saved {
		t.Fatal("a review was reused for a different environment")
	}
}

func TestStackReportsFailedBuildAndCancelledOperations(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		store := &stackTestStore{stack: &ComposeStack{ID: "stack", Revision: 3}, finished: make(chan string, 1)}
		service := NewComposeStackService(store, &stackTestRuntime{cancel: cancelled})
		if err := service.Deploy(context.Background(), "project", "stack"); err != nil {
			t.Fatal(err)
		}
		if store.claimed != 3 {
			t.Fatal("deployment did not claim the reviewed revision")
		}
		expected := "FAILED"
		if cancelled {
			expected = "INTERRUPTED"
			if err := service.Cancel("project", "stack"); err != nil {
				t.Fatal(err)
			}
		}
		select {
		case status := <-store.finished:
			if status != expected {
				t.Fatalf("incorrect terminal state: %s", status)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("operation did not finish")
		}
	}
}

func TestStackBackupFailurePreventsRuntimeActivation(t *testing.T) {
	store := &stackTestStore{stack: &ComposeStack{ID: "stack", ProjectID: "project", Revision: 1}, finished: make(chan string, 1)}
	service := NewComposeStackService(store, &stackTestRuntime{cancel: true})
	service.BeforeDeployment = func(ctx context.Context, project, service string) error {
		if project != "project" || service != "" {
			t.Error("incorrect backup scope")
		}
		return fmt.Errorf("required backup failed")
	}
	if err := service.Deploy(context.Background(), "project", "stack"); err != nil {
		t.Fatal(err)
	}
	select {
	case status := <-store.finished:
		if status != "FAILED" {
			t.Fatal(status)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("runtime activated despite failed backup")
	}
}

type stackTestRuntimeCustom struct {
	canonicalConfig string
}

func (r *stackTestRuntimeCustom) Canonical(context.Context, string, string, map[string]string) (string, error) {
	return r.canonicalConfig, nil
}
func (r *stackTestRuntimeCustom) ValidatePorts(context.Context, string, string) error { return nil }
func (r *stackTestRuntimeCustom) Results(context.Context, string) ([]ComposeServiceResult, error) {
	return nil, nil
}
func (r *stackTestRuntimeCustom) Apply(context.Context, *ComposeStack, func(string) error) error {
	return nil
}

func TestStackReviewDetectsSourceChangesAndRetiresRemovedServices(t *testing.T) {
	previousConfig := `{"services":{"web":{"image":"nginx:1.20"},"worker":{"image":"redis:6"},"oldsvc":{"image":"busybox"}}}`
	store := &stackTestStore{
		stack: &ComposeStack{
			ID:        "00000000-0000-0000-0000-000000000001",
			ProjectID: "project-1",
			Config:    previousConfig,
		},
	}
	runtime := &stackTestRuntimeCustom{
		canonicalConfig: `{"services":{"web":{"image":"nginx:1.25"},"worker":{"image":"redis:6"},"newapi":{"image":"golang:1.22"}}}`,
	}
	service := NewComposeStackService(store, runtime)
	req := ComposeStackRequest{
		ID:            "00000000-0000-0000-0000-000000000001",
		ProjectID:     "project-1",
		EnvironmentID: "env-1",
		Name:          "prod-stack",
		Content:       "version: '3'",
	}
	review, err := service.Review(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if review.Changes == nil {
		t.Fatalf("expected review changes to be non-nil")
	}
	if len(review.Changes.Added) != 1 || review.Changes.Added[0] != "newapi" {
		t.Errorf("expected added [newapi], got: %v", review.Changes.Added)
	}
	if len(review.Changes.Changed) != 1 || review.Changes.Changed[0] != "web" {
		t.Errorf("expected changed [web], got: %v", review.Changes.Changed)
	}
	if len(review.Changes.Removed) != 1 || review.Changes.Removed[0] != "oldsvc" {
		t.Errorf("expected removed [oldsvc], got: %v", review.Changes.Removed)
	}
	foundRetirementEffect := false
	for _, effect := range review.Effects {
		if strings.Contains(effect, "Removed services (oldsvc) will be stopped, unrouted, and pruned safely.") {
			foundRetirementEffect = true
			break
		}
	}
	if !foundRetirementEffect {
		t.Errorf("expected effects to note removed services retirement, got: %v", review.Effects)
	}
}

func TestStackStopRejectedDuringActiveDeployment(t *testing.T) {
	started := make(chan struct{})
	store := &stackTestStore{
		stack:    &ComposeStack{ID: "stack-active", ProjectID: "project", Revision: 1},
		finished: make(chan string, 1),
	}
	service := NewComposeStackService(store, &stackTestRuntime{cancel: true})
	service.BeforeDeployment = func(ctx context.Context, _, _ string) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}

	if err := service.Deploy(context.Background(), "project", "stack-active"); err != nil {
		t.Fatalf("deploy failed: %v", err)
	}
	<-started

	if err := service.Stop(context.Background(), "project", "stack-active"); err == nil {
		t.Fatal("expected Stop to fail while deployment is active (BACKING_UP)")
	}

	if err := service.Cancel("project", "stack-active"); err != nil {
		t.Fatalf("cancel failed: %v", err)
	}
	select {
	case <-store.finished:
	case <-time.After(2 * time.Second):
		t.Fatal("deployment did not finish after cancel")
	}

	// Also reject Stop when persisted status is BACKING_UP even without an in-memory runner entry.
	store.stack.Status = "BACKING_UP"
	freshService := NewComposeStackService(store, &stackTestRuntime{cancel: true})
	if err := freshService.Stop(context.Background(), "project", "stack-active"); err == nil {
		t.Fatal("expected Stop to fail when persisted stack status is BACKING_UP")
	}
}

func TestStackStopErrorsWhenRuntimeDoesNotSupportStop(t *testing.T) {
	store := &stackTestStore{
		stack:    &ComposeStack{ID: "stack-nostop", ProjectID: "project", Revision: 1, Status: "READY"},
		finished: make(chan string, 1),
	}
	service := NewComposeStackService(store, &stackTestRuntime{})
	if err := service.Stop(context.Background(), "project", "stack-nostop"); err == nil {
		t.Fatal("expected Stop to return an error when runtime does not implement Stop")
	}
	select {
	case status := <-store.finished:
		t.Fatalf("unexpected status update: %s", status)
	default:
	}
}
