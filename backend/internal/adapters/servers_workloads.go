package adapters

import (
	"context"

	"codedock/backend/internal/organizations"
	"codedock/backend/internal/servers"
	"codedock/backend/internal/servers/managed"
	"codedock/backend/internal/ssh"
)

// ServerSSHLookupAdapter exposes decrypted server SSH metadata to managed workloads.
type ServerSSHLookupAdapter struct {
	Repo  servers.Repository
	Users servers.UserLookup
	Orgs  organizations.OrganizationRepository
}

func (a *ServerSSHLookupAdapter) GetServerForSSH(ctx context.Context, serverID, userID string) (*ssh.Server, error) {
	if a == nil || a.Repo == nil {
		return nil, nil
	}
	if userID == "" {
		return nil, managed.ErrWorkloadNotAllowed
	}
	srv, err := a.Repo.GetByID(ctx, serverID)
	if err != nil || srv == nil {
		return nil, err
	}
	if !a.isAuthorized(ctx, srv, userID) {
		return nil, managed.ErrWorkloadNotAllowed
	}
	return &ssh.Server{
		ID:             srv.ID,
		OrganizationID: srv.OrganizationID,
		UserID:         srv.UserID,
		Name:           srv.Name,
		IPAddress:      srv.IPAddress,
		IsLocal:        srv.IsLocal,
		SSHHost:        srv.SSHHost,
		SSHPort:        srv.SSHPort,
		SSHUser:        srv.SSHUser,
		SSHAuthMethod:  srv.SSHAuthMethod,
		SSHKey:         srv.SSHKey,
		SSHPrivateKey:  srv.SSHPrivateKey,
		SSHPassword:    srv.SSHPassword,
		SSHTransport:   srv.SSHTransport,
		SSHJumpHost:    srv.SSHJumpHost,
		Status:         ssh.ServerStatus(srv.Status),
	}, nil
}

func (a *ServerSSHLookupAdapter) isAuthorized(ctx context.Context, srv *servers.Server, userID string) bool {
	if srv.UserID != "" && srv.UserID == userID {
		return true
	}
	if a.Users != nil {
		if user, err := a.Users.GetUserByID(ctx, userID); err == nil && user != nil {
			if user.Role == "owner" || user.Role == "admin" {
				return true
			}
		}
	}
	if srv.OrganizationID != "" && a.Orgs != nil {
		if member, err := a.Orgs.GetMember(ctx, srv.OrganizationID, userID); err == nil && member != nil {
			if member.Status == organizations.MemberStatusActive || member.Status == organizations.MemberStatusAccepted {
				return true
			}
		}
	}
	return false
}

var _ managed.ServerLookup = (*ServerSSHLookupAdapter)(nil)
