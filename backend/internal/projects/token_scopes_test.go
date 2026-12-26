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
func (stubTokenRepo) ListMembers(context.Context, string) ([]*ProjectMember, error) {
	return nil, nil
}
func (stubTokenRepo) AddMember(_ context.Context, projectID, email, permission string) (*ProjectMember, error) {
	return &ProjectMember{ID: "pm-1", ProjectID: projectID, Email: email, Permission: permission, Status: "invited"}, nil
}
func (stubTokenRepo) RemoveMember(context.Context, string, string) error { return nil }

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

func TestProjectSettingsMembersValidationAndRollbackCapacity(t *testing.T) {
	svc := NewProjectSettingsService(stubTokenRepo{})
	if _, err := svc.AddMember(context.Background(), "proj-1", "invalid", "member"); !errors.Is(err, ErrInvalidMemberEmail) {
		t.Fatalf("expected ErrInvalidMemberEmail, got %v", err)
	}
	if _, err := svc.AddMember(context.Background(), "proj-1", "a@b.com", "superadmin"); !errors.Is(err, ErrInvalidMemberPermission) {
		t.Fatalf("expected ErrInvalidMemberPermission, got %v", err)
	}
	m, err := svc.AddMember(context.Background(), "proj-1", " Dev@Example.com ", "ADMIN")
	if err != nil || m.Email != "dev@example.com" || m.Permission != "admin" {
		t.Fatalf("unexpected member result: (%+v, %v)", m, err)
	}

	window := 8
	capDefault := buildRollbackCapacity(&ProjectConfig{})
	if capDefault.Window != defaultRollbackWindow || capDefault.Source != "instance-default" || capDefault.Strategy != "snapshot" {
		t.Fatalf("unexpected default capacity: %+v", capDefault)
	}
	capExplicit := buildRollbackCapacity(&ProjectConfig{DefaultRollbackStrategy: "git", RollbackWindow: &window})
	if capExplicit.Window != 8 || capExplicit.Source != "explicit" || capExplicit.Strategy != "git" || capExplicit.Explicit == nil || *capExplicit.Explicit != 8 {
		t.Fatalf("unexpected explicit capacity: %+v", capExplicit)
	}
}
