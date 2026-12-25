package adapters

import (
	"context"
	"encoding/json"
	"testing"

	composemod "codedock/backend/internal/compose"
	"codedock/backend/internal/projects/canvas"
)

type stubCanvasRepo struct {
	envID string
	req   canvas.TopologyApplyRequest
}

func (r *stubCanvasRepo) ListCanvasSummaries(context.Context, string) ([]canvas.CanvasSummary, error) {
	return nil, nil
}
func (r *stubCanvasRepo) GetCanvasSummary(context.Context, string) (*canvas.CanvasSummary, error) {
	return nil, nil
}
func (r *stubCanvasRepo) GetEnvironmentCanvas(context.Context, string) (*canvas.EnvironmentCanvas, error) {
	return nil, nil
}
func (r *stubCanvasRepo) ApplyTopology(_ context.Context, envID string, req canvas.TopologyApplyRequest) error {
	r.envID = envID
	r.req = req
	return nil
}

type stubComposeStore struct {
	stack *composemod.ComposeStack
}

func (s *stubComposeStore) List(context.Context, string) ([]composemod.ComposeStack, error) {
	return nil, nil
}
func (s *stubComposeStore) Get(context.Context, string, string) (*composemod.ComposeStack, error) {
	return s.stack, nil
}
func (s *stubComposeStore) Save(context.Context, *composemod.ComposeStack, int) error { return nil }
func (s *stubComposeStore) Claim(context.Context, string, string, int) error          { return nil }
func (s *stubComposeStore) Observe(context.Context, string, string, string, string) error {
	return nil
}
func (s *stubComposeStore) ObserveRevision(context.Context, string, int, string, string, string) error {
	return nil
}
func (s *stubComposeStore) Recover(context.Context) error { return nil }

func TestCanvasServiceAdapterApplyTopology(t *testing.T) {
	want := canvas.TopologyApplyRequest{
		Revision: "rev-7",
		Dependencies: []canvas.CanvasEdge{
			{Source: "db-1", Target: "app-1", Kind: "dependency"},
		},
	}

	cases := []struct {
		name string
		in   any
	}{
		{name: "value", in: want},
		{name: "pointer", in: &want},
		{name: "map", in: map[string]any{
			"revision": "rev-7",
			"dependencies": []map[string]any{
				{"source": "db-1", "target": "app-1", "kind": "dependency"},
			},
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &stubCanvasRepo{}
			adapter := &CanvasServiceAdapter{Cs: canvas.NewCanvasService(repo)}
			if err := adapter.ApplyTopology(context.Background(), "env-1", tc.in); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if repo.envID != "env-1" || repo.req.Revision != want.Revision || len(repo.req.Dependencies) != 1 {
				t.Fatalf("forwarded (%q, %+v), want (env-1, %+v)", repo.envID, repo.req, want)
			}
			if repo.req.Dependencies[0] != want.Dependencies[0] {
				t.Fatalf("forwarded dependency = %+v, want %+v", repo.req.Dependencies[0], want.Dependencies[0])
			}
		})
	}

	repo := &stubCanvasRepo{}
	adapter := &CanvasServiceAdapter{Cs: canvas.NewCanvasService(repo)}
	if err := adapter.ApplyTopology(context.Background(), "env-1", "bad-payload"); err == nil {
		t.Fatal("expected error for invalid request type")
	}
	if repo.envID != "" {
		t.Fatalf("expected repo not to be called, got %q", repo.envID)
	}
}

func TestComposeStackAdapterConfigIncludesContent(t *testing.T) {
	store := &stubComposeStore{
		stack: &composemod.ComposeStack{
			ID:        "stack-1",
			ProjectID: "proj-1",
			Name:      "web",
			Config:    "services:\n  web:\n    image: nginx\n",
		},
	}
	adapter := &ComposeStackAdapter{Cs: composemod.NewComposeStackService(store, nil)}
	res, err := adapter.Config(context.Background(), "proj-1", "stack-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal config response: %v", err)
	}
	var decoded struct {
		Stack   composemod.ComposeStack `json:"stack"`
		Content string                  `json:"content"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal config response: %v", err)
	}
	if decoded.Stack.ID != "stack-1" {
		t.Fatalf("stack.id = %q, want stack-1", decoded.Stack.ID)
	}
	if decoded.Content != store.stack.Config {
		t.Fatalf("content = %q, want %q", decoded.Content, store.stack.Config)
	}
}
