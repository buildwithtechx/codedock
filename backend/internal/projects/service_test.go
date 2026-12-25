package projects

import (
	"context"
	"testing"

	"codedock/backend/internal/organizations"
	"codedock/backend/internal/users"
)

type stubProjectRepo struct {
	ProjectRepository
	projects map[string]*ProjectConfig
}

func (s *stubProjectRepo) Get(_ context.Context, id string) (*ProjectConfig, error) {
	return s.projects[id], nil
}

type stubOrgRepo struct {
	members map[string]*organizations.OrganizationMember
}

func (s *stubOrgRepo) GetMember(_ context.Context, orgID, userID string) (*organizations.OrganizationMember, error) {
	return s.members[orgID+":"+userID], nil
}

func TestServicePermissionsAcceptAcceptedAndActiveMembers(t *testing.T) {
	pr := &stubProjectRepo{
		projects: map[string]*ProjectConfig{
			"proj-1": {ID: "proj-1", OrganizationID: "org-1"},
		},
	}
	or := &stubOrgRepo{
		members: map[string]*organizations.OrganizationMember{
			"org-1:u-accepted": {OrganizationID: "org-1", UserID: "u-accepted", Status: organizations.MemberStatusAccepted, Permission: organizations.MemberPermissionMember},
			"org-1:u-active":   {OrganizationID: "org-1", UserID: "u-active", Status: organizations.MemberStatusActive, Permission: organizations.MemberPermissionAdmin},
			"org-1:u-pending":  {OrganizationID: "org-1", UserID: "u-pending", Status: organizations.MemberStatusPending, Permission: organizations.MemberPermissionOwner},
		},
	}
	svc := NewService(pr, or)
	ctx := context.Background()

	cases := []struct {
		name    string
		userID  string
		minPerm organizations.MemberPermission
		want    bool
	}{
		{"accepted member read", "u-accepted", organizations.MemberPermissionMember, true},
		{"accepted member admin denied", "u-accepted", organizations.MemberPermissionAdmin, false},
		{"active admin member read", "u-active", organizations.MemberPermissionMember, true},
		{"active admin allowed", "u-active", organizations.MemberPermissionAdmin, true},
		{"active admin owner denied", "u-active", organizations.MemberPermissionOwner, false},
		{"pending owner denied", "u-pending", organizations.MemberPermissionMember, false},
		{"missing user denied", "u-none", organizations.MemberPermissionMember, false},
	}

	for _, tc := range cases {
		t.Run("HasPermission/"+tc.name, func(t *testing.T) {
			if got := svc.HasPermission(ctx, "proj-1", tc.userID, users.UserRoleMember, tc.minPerm); got != tc.want {
				t.Fatalf("HasPermission() = %v, want %v", got, tc.want)
			}
		})
		t.Run("HasOrgPermission/"+tc.name, func(t *testing.T) {
			if got := svc.HasOrgPermission(ctx, "org-1", tc.userID, users.UserRoleMember, tc.minPerm); got != tc.want {
				t.Fatalf("HasOrgPermission() = %v, want %v", got, tc.want)
			}
		})
	}
}
