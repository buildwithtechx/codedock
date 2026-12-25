package projects

import (
	"context"
	"errors"
	"testing"
)

type stubTokenRepo struct{}

func (stubTokenRepo) CreateToken(context.Context, *ProjectToken, string) error { return nil }
func (stubTokenRepo) GetTokenByHash(context.Context, string) (*ProjectToken, error) {
	return nil, nil
}
func (stubTokenRepo) UpdateTokenLastUsed(context.Context, string) error { return nil }
func (stubTokenRepo) ListTokensByProject(context.Context, string) ([]*ProjectToken, error) {
	return nil, nil
}
func (stubTokenRepo) DeleteToken(context.Context, string, string) error { return nil }

func TestCreateTokenValidatesScopes(t *testing.T) {
	svc := NewProjectSettingsService(stubTokenRepo{})

	for _, bad := range [][]string{
		{"*"},
		{"admin"},
		{"deployments:read", "server:write"},
		{"backup:read"},
		{"database:manage"},
	} {
		_, _, err := svc.CreateToken(context.Background(), &ProjectToken{
			ProjectID: "proj-1",
			Name:      "bad-token",
			Scopes:    bad,
		})
		if !errors.Is(err, ErrInvalidTokenScope) {
			t.Fatalf("scopes %v: expected ErrInvalidTokenScope, got %v", bad, err)
		}
	}

	tok, raw, err := svc.CreateToken(context.Background(), &ProjectToken{
		ProjectID: "proj-1",
		Name:      "ci-token",
		Scopes:    []string{" deployments:read ", "logs:read", "deployments:read"},
	})
	if err != nil {
		t.Fatalf("valid scopes failed: %v", err)
	}
	if raw == "" || len(tok.Scopes) != 2 || tok.Scopes[0] != "deployments:read" || tok.Scopes[1] != "logs:read" {
		t.Fatalf("unexpected created token scopes: %+v", tok.Scopes)
	}
}
