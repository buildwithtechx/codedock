package adapters

import (
	"context"
	"errors"
	"testing"

	deploymentsmod "codedock/backend/internal/deployments"
	"codedock/backend/internal/organizations"
	"codedock/backend/internal/servers"
	"codedock/backend/internal/servers/managed"
)

type stubServerRepo struct {
	servers.Repository
	byID map[string]*servers.Server
}

func (r *stubServerRepo) GetByID(_ context.Context, id string) (*servers.Server, error) {
	return r.byID[id], nil
}

type stubServerUserLookup struct {
	users map[string]*servers.UserInfo
}

func (u *stubServerUserLookup) GetUserByID(_ context.Context, id string) (*servers.UserInfo, error) {
	return u.users[id], nil
}

type stubOrgRepo struct {
	organizations.OrganizationRepository
	members map[string]*organizations.OrganizationMember
}

func (o *stubOrgRepo) GetMember(_ context.Context, orgID, userID string) (*organizations.OrganizationMember, error) {
	return o.members[orgID+":"+userID], nil
}

func TestServerSSHLookupAdapterAuthorization(t *testing.T) {
	adapter := &ServerSSHLookupAdapter{
		Repo: &stubServerRepo{
			byID: map[string]*servers.Server{
				"srv-1":     {ID: "srv-1", UserID: "owner-1", OrganizationID: "org-1", Name: "prod"},
				"srv-local": {ID: "srv-local", UserID: "owner-1", IsLocal: true, Name: "local"},
			},
		},
		Users: &stubServerUserLookup{
			users: map[string]*servers.UserInfo{
				"admin-1": {ID: "admin-1", Role: "admin"},
				"other-1": {ID: "other-1", Role: "member"},
			},
		},
		Orgs: &stubOrgRepo{
			members: map[string]*organizations.OrganizationMember{
				"org-1:org-member":  {OrganizationID: "org-1", UserID: "org-member", Status: organizations.MemberStatusAccepted},
				"org-1:org-pending": {OrganizationID: "org-1", UserID: "org-pending", Status: organizations.MemberStatusPending},
			},
		},
	}

	ctx := context.Background()

	// Owner, global admin, and accepted org member allowed.
	for _, tc := range []struct {
		serverID string
		userID   string
	}{
		{"srv-1", "owner-1"},
		{"srv-1", "admin-1"},
		{"srv-1", "org-member"},
		{"srv-local", "admin-1"},
	} {
		srv, err := adapter.GetServerForSSH(ctx, tc.serverID, tc.userID)
		if err != nil || srv == nil {
			t.Fatalf("expected (%s, %s) allowed, got srv=%v err=%v", tc.serverID, tc.userID, srv, err)
		}
	}

	// Empty user, unrelated user, pending org member, and non-admin on local server denied.
	for _, tc := range []struct {
		serverID string
		userID   string
	}{
		{"srv-1", ""},
		{"srv-1", "other-1"},
		{"srv-1", "org-pending"},
		{"srv-local", "other-1"},
	} {
		srv, err := adapter.GetServerForSSH(ctx, tc.serverID, tc.userID)
		if !errors.Is(err, managed.ErrWorkloadNotAllowed) || srv != nil {
			t.Fatalf("expected (%s, %s) denied with ErrWorkloadNotAllowed, got srv=%v err=%v", tc.serverID, tc.userID, srv, err)
		}
	}
}

func TestDeployEngineAdapterResolveContainerImageNilDocker(t *testing.T) {
	var nilAdapter *DeployEngineAdapter
	if got := nilAdapter.ResolveContainerImage(context.Background(), "cid"); got != "" {
		t.Fatalf("expected empty string for nil adapter, got %q", got)
	}
	if got := (&DeployEngineAdapter{}).ResolveContainerImage(context.Background(), "cid"); got != "" {
		t.Fatalf("expected empty string for nil deployer, got %q", got)
	}
	deployer := deploymentsmod.NewDeployer(nil, nil)
	if got := (&DeployEngineAdapter{Deployer: deployer}).ResolveContainerImage(context.Background(), "cid"); got != "" {
		t.Fatalf("expected empty string for nil docker client, got %q", got)
	}
}
