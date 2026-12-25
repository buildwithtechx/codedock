package deployments

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"

	"codedock/backend/configs"
	appsmod "codedock/backend/internal/apps"
	"codedock/backend/internal/build"
)

func ApplyCustomDNS(hostCfg *container.HostConfig, customDNS string) {
	if strings.TrimSpace(customDNS) == "" {
		return
	}
	parts := strings.Split(customDNS, ",")
	var dnsList []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			dnsList = append(dnsList, p)
		}
	}
	if len(dnsList) > 0 {
		hostCfg.DNS = dnsList
	}
}

func (d *Deployer) getEnvironmentVariables(ctx context.Context, app *appsmod.AppService, logWriter io.Writer) (map[string]string, error) {
	envVarsMap, err := d.store.GetEnvVars(app.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("load shared project variables: %w", err)
	}

	if envVarsMap == nil {
		envVarsMap = make(map[string]string)
	}

	if d.ScopedEnvProvider != nil {
		providerVars, err := d.ScopedEnvProvider(ctx, app.ProjectID, app.EnvironmentID)
		if err != nil {
			return nil, err
		}
		for key, value := range providerVars {
			if _, exists := envVarsMap[key]; !exists {
				envVarsMap[key] = value
			}
		}
	} else if d.EnvProvider != nil {
		providerVars, err := d.EnvProvider(app.ProjectID)
		if err == nil {
			for k, v := range providerVars {
				if _, exists := envVarsMap[k]; !exists {
					envVarsMap[k] = v
				}
			}
		}
	}

	appVars, err := d.store.ListServiceVariables(app.ID)
	if err != nil {
		return nil, fmt.Errorf("load application variables: %w", err)
	}
	{
		for _, v := range appVars {
			envVarsMap[v.Key] = v.Value
		}
	}

	var registry map[string]map[string]string
	if d.ScopedEnvInterpolator != nil {
		var err error
		registry, err = d.ScopedEnvInterpolator(ctx, app.ProjectID, app.EnvironmentID)
		if err != nil {
			return nil, err
		}
	} else if d.EnvInterpolator != nil {
		registry, _ = d.EnvInterpolator(app.ProjectID)
	}
	return build.InterpolateEnvVarsStrict(envVarsMap, registry)
}

func defaultAppPort() int {
	return config.Get().Defaults.AppPort
}

func defaultMemoryMB() int {
	return int(config.Get().Defaults.MemoryMB)
}

func defaultCPURequest() float64 {
	return config.Get().Defaults.CPU
}

func (d *Deployer) verifyHealthCheck(ctx context.Context, app *appsmod.AppService, containerName, routeHost string, logWriter io.Writer) error {
	if app.RuntimeMode == appsmod.RuntimeModeWorker {
		if logWriter != nil {
			fmt.Fprintf(logWriter, "✅ [Deployer] Worker mode detected. Skipping HTTP health check.\n")
		}
		return nil
	}
	healthy := d.waitForHealthyContainer(ctx, containerName, app.HealthCheckPath, app.InternalPort, routeHost)
	if !healthy {
		verdict := DiagnoseContainerFailure(ctx, d.containerManager, containerName)
		_ = d.containerManager.StopAndRemove(ctx, containerName)
		if logWriter != nil {
			if verdict.ResourceIssue != "" {
				fmt.Fprintf(logWriter, "❌ [Deployer] Resource failure detected: %s\n", verdict.ResourceIssue)
			}
			if verdict.LogTail != "" {
				fmt.Fprintf(logWriter, "Last container logs:\n%s\n", verdict.LogTail)
			}
			fmt.Fprintf(logWriter, "❌ [Deployer] Health check failed. Rolling back to previous version.\n")
		}
		if verdict.ResourceIssue != "" {
			return NewResourceFailureError(verdict.ResourceIssue, fmt.Sprintf("deployment failed (%s): health check unsuccessful", verdict.ResourceIssue))
		}
		return fmt.Errorf("health check failed, deployment aborted")
	}
	return nil
}

func probeHTTP(ctx context.Context, targetURL, hostHeader string) bool {
	return probeHTTPWithTLS(ctx, targetURL, hostHeader, "")
}

func probeHTTPWithTLS(ctx context.Context, targetURL, hostHeader, tlsServerName string) bool {
	client := http.Client{Timeout: 2 * time.Second}
	if tlsServerName != "" {
		tr := &http.Transport{
			TLSClientConfig: &tls.Config{
				ServerName:         tlsServerName,
				InsecureSkipVerify: true,
			},
		}
		defer tr.CloseIdleConnections()
		client.Transport = tr
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return false
	}
	if hostHeader != "" {
		request.Host = hostHeader
	}
	resp, err := client.Do(request)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 400
}

func healthCheckMaxRetries(timeoutSeconds int) int {
	if timeoutSeconds <= 0 {
		return 30
	}
	retries := timeoutSeconds / 2
	if retries < 1 {
		return 1
	}
	return retries
}

func traefikProbeTarget(routeHost, checkPath string, httpPort, httpsPort int) (targetURL, tlsServerName string) {
	if httpPort <= 0 {
		httpPort = 80
	}
	if httpsPort <= 0 {
		httpsPort = 443
	}
	if isLocalOnlyHost(routeHost) {
		return fmt.Sprintf("http://127.0.0.1:%d%s", httpPort, checkPath), ""
	}
	return fmt.Sprintf("https://127.0.0.1:%d%s", httpsPort, checkPath), routeHost
}

func (d *Deployer) waitForHealthyContainer(ctx context.Context, containerName string, healthCheckPath string, internalPort int, routeHost string) bool {
	maxRetries := healthCheckMaxRetries(config.Get().Limits.DeploymentTimeout)
	checkPath := healthCheckPath
	if checkPath == "" {
		checkPath = "/"
	}
	traefikCfg := config.Get().Traefik
	for i := 0; i < maxRetries; i++ {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(2 * time.Second):
		}
		inspect, err := d.containerManager.Inspect(ctx, containerName)
		if err != nil || !inspect.State.Running {
			continue
		}

		containerIP := ""
		if inspect.NetworkSettings != nil {
			for _, net := range inspect.NetworkSettings.Networks {
				if net.IPAddress != "" {
					containerIP = net.IPAddress
					break
				}
			}
		}
		if containerIP == "" {
			containerIP = containerName
		}
		targetURL := fmt.Sprintf("http://%s:%d%s", containerIP, internalPort, checkPath)
		if probeHTTP(ctx, targetURL, "") {
			return true
		}
		// Fallback via local Traefik proxy for environments where bridge IPs are
		// not directly routable from the daemon host (e.g. WSL2 / Docker Desktop).
		if routeHost != "" {
			proxyURL, tlsServerName := traefikProbeTarget(routeHost, checkPath, traefikCfg.HTTPPort, traefikCfg.HTTPSPort)
			if probeHTTPWithTLS(ctx, proxyURL, routeHost, tlsServerName) {
				return true
			}
		}
	}
	return false
}
