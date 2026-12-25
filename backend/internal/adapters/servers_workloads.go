package adapters

import (
	"context"

	"codedock/backend/internal/servers"
	"codedock/backend/internal/servers/managed"
	"codedock/backend/internal/ssh"
)

// ServerSSHLookupAdapter exposes decrypted server SSH metadata to managed workloads.
type ServerSSHLookupAdapter struct {
	Repo servers.Repository
}

func (a *ServerSSHLookupAdapter) GetServerForSSH(ctx context.Context, serverID, _ string) (*ssh.Server, error) {
	if a == nil || a.Repo == nil {
		return nil, nil
	}
	srv, err := a.Repo.GetByID(ctx, serverID)
	if err != nil || srv == nil {
		return nil, err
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

var _ managed.ServerLookup = (*ServerSSHLookupAdapter)(nil)
