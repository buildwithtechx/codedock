package deployments

import (
	"context"
	"io"

	appsmod "codedock/backend/internal/apps"
)

func (d *Deployer) NativeEnvironment(ctx context.Context, app *appsmod.AppService, logs io.Writer) (map[string]string, error) {
	return d.getEnvironmentVariables(ctx, app, logs)
}
