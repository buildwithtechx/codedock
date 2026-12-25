package build

import (
	"context"
	"fmt"
	"io"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"

	"codedock/backend/internal/backups/storage"
)

type DockerfileBuilder struct {
	dockerClient *client.Client
}

func NewDockerfileBuilder(dockerClient *client.Client) *DockerfileBuilder {
	return &DockerfileBuilder{dockerClient: dockerClient}
}

func (d *DockerfileBuilder) Build(ctx context.Context, opts BuildOptions) (string, error) {
	imageTag := buildImageTag(opts)
	if opts.LogWriter != nil {
		fmt.Fprintf(opts.LogWriter, "📦 [Dockerfile] Packaging build context from %s...\n", opts.SourceDir)
	}
	tarContext, err := storage.CreateTarContext(opts.SourceDir)
	if err != nil {
		return "", fmt.Errorf("failed to create tar context: %w", err)
	}
	dockerfilePath := opts.DockerfilePath
	if dockerfilePath == "" {
		dockerfilePath = "Dockerfile"
	}
	buildArgs := make(map[string]*string)
	for k, v := range opts.EnvVars {
		val := v
		buildArgs[k] = &val
	}

	cacheFrom := []string{imageTag}
	if opts.ServiceID != "" {
		latestTag := buildImageTag(BuildOptions{ServiceID: opts.ServiceID})
		if latestTag != imageTag {
			cacheFrom = append(cacheFrom, latestTag)
		}
	}
	buildOptions := types.ImageBuildOptions{
		Tags:       []string{imageTag},
		Dockerfile: dockerfilePath,
		Remove:     true,
		CacheFrom:  cacheFrom,
		BuildArgs:  buildArgs,
	}
	resp, err := d.dockerClient.ImageBuild(ctx, tarContext, buildOptions)
	if err != nil {
		return "", fmt.Errorf("docker image build request failed: %w", err)
	}
	defer resp.Body.Close()
	if opts.LogWriter != nil {
		_, _ = io.Copy(opts.LogWriter, resp.Body)
	} else {
		_, _ = io.Copy(io.Discard, resp.Body)
	}
	return imageTag, nil
}
