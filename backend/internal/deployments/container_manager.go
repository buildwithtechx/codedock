package deployments

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"

	appsmod "codedock/backend/internal/apps"
	"codedock/backend/internal/monitoring/observability"
	"codedock/backend/internal/networking"
	"codedock/backend/internal/utils"
)

type ContainerManager struct {
	dockerClient *client.Client
	store        ContainerManagerStore
	volumes      VolumeOperations
}

func NewContainerManager(dockerClient *client.Client, st ContainerManagerStore) *ContainerManager {
	return &ContainerManager{dockerClient: dockerClient, store: st}
}

type ContainerRunOptions struct {
	NetworkName            string `json:"networkName,omitempty"`
	Name                   string
	ImageTag               string
	ServiceID              string
	ProjectID              string
	PreviousContainerID    string
	Domain                 string
	Hosts                  []RouteHost
	InternalPort           int
	RuntimeMode            appsmod.RuntimeMode
	Envs                   []string
	Cmd                    []string
	MemoryLimitMB          int
	SwapDisabled           bool
	CPURequest             float64
	HealthCheckPath        string
	Volumes                []appsmod.ServiceVolume
	MaintenanceMode        bool
	StopGracePeriodSeconds int
	LogDrains              []*appsmod.LogDrain
	ExtraLabels            map[string]string
}

func (c *ContainerManager) CreateAndStart(ctx context.Context, opts ContainerRunOptions) (string, error) {
	release, err := c.acquireService(opts.ServiceID)
	if err != nil {
		return "", err
	}
	defer release()
	return c.createAndStart(ctx, opts)
}

func (c *ContainerManager) createAndStart(ctx context.Context, opts ContainerRunOptions) (string, error) {
	containerPort, err := nat.NewPort("tcp", fmt.Sprintf("%d", opts.InternalPort))
	if err != nil {
		return "", fmt.Errorf("invalid port definition: %w", err)
	}

	if opts.MaintenanceMode {
		customHTML := c.getCustomProxyErrorPage()
		host := opts.Domain
		if host == "" && len(opts.Hosts) > 0 {
			host = opts.Hosts[0].Host
		}
		_, pageHTML := networking.RenderErrorPage("maintenance", host, customHTML)
		encoded := base64.StdEncoding.EncodeToString([]byte(pageHTML))
		opts.ImageTag = "nginx:alpine"
		opts.Cmd = []string{"/bin/sh", "-c", fmt.Sprintf("printf '%%s' '%s' | base64 -d > /usr/share/nginx/html/index.html && exec nginx -g 'daemon off;'", encoded)}
		opts.InternalPort = 80
		opts.HealthCheckPath = "/"
		var err error
		containerPort, err = nat.NewPort("tcp", "80")
		if err != nil {
			return "", fmt.Errorf("invalid default port definition: %w", err)
		}
	}

	config := &container.Config{
		Image:  opts.ImageTag,
		Env:    opts.Envs,
		Cmd:    opts.Cmd,
		Labels: map[string]string{},
	}
	for key, value := range opts.ExtraLabels {
		config.Labels[key] = value
	}
	config.Labels["codedock.service_id"] = opts.ServiceID

	if opts.HealthCheckPath != "" {
	}

	if opts.RuntimeMode != appsmod.RuntimeModeWorker {
		config.ExposedPorts = nat.PortSet{containerPort: struct{}{}}
		if opts.ServiceID != "" && len(opts.Hosts) > 0 {
			config.Labels = c.buildTraefikLabels(opts.ServiceID, opts.Hosts, opts.InternalPort, opts.HealthCheckPath, opts.ExtraLabels)
		}
	} else {
		filtered := make([]string, 0, len(opts.Envs)+1)
		for _, e := range opts.Envs {
			if !strings.HasPrefix(e, "PORT=") {
				filtered = append(filtered, e)
			}
		}
		filtered = append(filtered, "PORT")
		config.Env = filtered
	}

	config.Labels["codedock.service_id"] = opts.ServiceID
	var binds []string
	if len(opts.Volumes) > 0 {
		for _, v := range opts.Volumes {
			if err := validateHostPath(v.HostPath, opts.ServiceID); err != nil {
				return "", fmt.Errorf("invalid volume host path %s: %w", v.HostPath, err)
			}
			binds = append(binds, fmt.Sprintf("%s:%s", v.HostPath, v.ContainerPath))
		}
	}

	resolvedBinds, err := ResolveImageVolumeBinds(ctx, c.dockerClient, opts.ServiceID, opts.ProjectID, binds, opts.ImageTag, opts.PreviousContainerID)
	if err != nil {
		return "", fmt.Errorf("resolve image volume binds: %w", err)
	}
	binds = resolvedBinds

	networkName := opts.NetworkName
	if networkName == "" {
		networkName = utils.GetRuntimeNetwork()
	}
	memBytes := utils.MegaBytesToBytes(opts.MemoryLimitMB)
	hostConfig := &container.HostConfig{
		RestartPolicy: container.RestartPolicy{Name: "always"},
		Resources: container.Resources{
			Memory:   memBytes,
			NanoCPUs: utils.CPURequestToNanoCPUs(opts.CPURequest),
		},
		NetworkMode: container.NetworkMode(networkName),
		DNS:         c.getCustomDNSResolvers(),
		Binds:       binds,
	}
	if opts.SwapDisabled && memBytes > 0 {
		hostConfig.Resources.MemorySwap = memBytes
	}
	if opts.StopGracePeriodSeconds > 0 {
		timeout := opts.StopGracePeriodSeconds
		config.StopTimeout = &timeout
	}

	resp, err := c.dockerClient.ContainerCreate(ctx, config, hostConfig, nil, nil, opts.Name)
	if err != nil {
		return "", fmt.Errorf("docker container create failed: %w", err)
	}
	if err := c.dockerClient.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cleanupErr := c.dockerClient.ContainerRemove(cleanupCtx, resp.ID, container.RemoveOptions{Force: true})
		if cleanupErr != nil {
			return "", fmt.Errorf("start container: %w; cleanup: %v", err, cleanupErr)
		}
		return "", fmt.Errorf("docker container start failed: %w", err)
	}

	if len(opts.LogDrains) > 0 {
		drains := make([]*observability.LogDrain, len(opts.LogDrains))
		for i, d := range opts.LogDrains {
			drains[i] = &observability.LogDrain{
				ID:          d.ID,
				ServiceID:   d.ServiceID,
				ProjectID:   d.ProjectID,
				DrainType:   observability.LogDrainType(d.DrainType),
				EndpointURL: d.EndpointURL,
				AuthToken:   d.AuthToken,
				CreatedAt:   d.CreatedAt,
				UpdatedAt:   d.UpdatedAt,
			}
		}
		observability.StartLogDrains(context.Background(), c.dockerClient, resp.ID, opts.Name, drains)
	}

	return resp.ID, nil
}

func (c *ContainerManager) buildTraefikLabels(serviceID string, hosts []RouteHost, internalPort int, healthCheckPath string, extra map[string]string) map[string]string {
	labels := map[string]string{}
	for k, v := range extra {
		labels[k] = v
	}
	traefikService := serviceID
	rolloutShort := ""
	if rollout := strings.TrimSpace(extra["codedock.rollout"]); rollout != "" {
		if len(rollout) > 8 {
			rollout = rollout[:8]
		}
		rolloutShort = rollout
		traefikService = fmt.Sprintf("%s-%s", serviceID, rollout)
	}
	labels["traefik.enable"] = "true"
	labels[fmt.Sprintf("traefik.http.services.%s.loadbalancer.server.port", traefikService)] = fmt.Sprintf("%d", internalPort)

	if healthCheckPath != "" {
		labels[fmt.Sprintf("traefik.http.services.%s.loadbalancer.healthcheck.path", traefikService)] = healthCheckPath
		labels[fmt.Sprintf("traefik.http.services.%s.loadbalancer.healthcheck.interval", traefikService)] = "10s"
		labels[fmt.Sprintf("traefik.http.services.%s.loadbalancer.healthcheck.timeout", traefikService)] = "5s"
	}

	if rolloutShort != "" && len(hosts) > 0 {
		probeRouter := traefikService + "-probe"
		labels[fmt.Sprintf("traefik.http.routers.%s.rule", probeRouter)] = fmt.Sprintf("Host(`%s`)", rolloutProbeHost(rolloutShort))
		labels[fmt.Sprintf("traefik.http.routers.%s.entrypoints", probeRouter)] = "web"
		labels[fmt.Sprintf("traefik.http.routers.%s.service", probeRouter)] = traefikService
	}

	for i, host := range hosts {
		router := traefikService
		if i > 0 {
			router = fmt.Sprintf("%s-%d", traefikService, i)
		}
		rule := fmt.Sprintf("Host(`%s`)", host.Host)
		if host.PathPrefix != "" {
			rule = fmt.Sprintf("%s && PathPrefix(`%s`)", rule, host.PathPrefix)
		}
		labels[fmt.Sprintf("traefik.http.routers.%s.rule", router)] = rule
		labels[fmt.Sprintf("traefik.http.routers.%s.service", router)] = traefikService
		if isLocalOnlyHost(host.Host) {
			labels[fmt.Sprintf("traefik.http.routers.%s.entrypoints", router)] = "web"
		} else {
			labels[fmt.Sprintf("traefik.http.routers.%s.tls", router)] = "true"
			labels[fmt.Sprintf("traefik.http.routers.%s.tls.certresolver", router)] = "letsencrypt"
		}

		routerKey := fmt.Sprintf("traefik.http.routers.%s.middlewares", router)
		if networking.ErrorPagesMiddlewareEnabled() {
			appendRouterMiddleware(labels, routerKey, networking.ErrorPagesMiddlewareRef)
		}

		if host.Protected {
			mwLabels, mwName := networking.BuildRouteProtectionMiddlewareLabels(router, 8080)
			for k, v := range mwLabels {
				labels[k] = v
			}
			appendRouterMiddleware(labels, routerKey, mwName)
		}
	}
	return labels
}

func isLocalOnlyHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	return h == "localhost" || h == "127.0.0.1" ||
		strings.HasSuffix(h, ".localhost") ||
		strings.HasSuffix(h, ".local") ||
		strings.HasSuffix(h, ".127-0-0-1.sslip.io") ||
		strings.HasSuffix(h, ".127-0-0-1.nip.io")
}

func (c *ContainerManager) getCustomDNSResolvers() []string {
	if c.store == nil {
		return nil
	}
	settings, _ := c.store.GetServerSettings()
	if settings == nil || strings.TrimSpace(settings.CustomDNSResolvers) == "" {
		return nil
	}

	parts := strings.Split(settings.CustomDNSResolvers, ",")
	var dnsList []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			dnsList = append(dnsList, p)
		}
	}
	return dnsList
}

func (c *ContainerManager) getCustomProxyErrorPage() string {
	if c.store == nil {
		return ""
	}
	settings, _ := c.store.GetServerSettings()
	if settings == nil {
		return ""
	}
	return settings.ProxyErrorPage
}

func appendRouterMiddleware(labels map[string]string, key, mwName string) {
	existing := strings.TrimSpace(labels[key])
	if existing == "" {
		labels[key] = mwName
		return
	}
	for _, part := range strings.Split(existing, ",") {
		if strings.TrimSpace(part) == mwName {
			return
		}
	}
	labels[key] = existing + "," + mwName
}
