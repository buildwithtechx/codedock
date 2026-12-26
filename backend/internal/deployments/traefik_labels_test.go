package deployments

import (
	"testing"

	config "codedock/backend/configs"
)

func TestBuildTraefikLabelsRoutesEveryHostOnOnePort(t *testing.T) {
	cfg := config.Get()
	prev := cfg.Traefik.DockerHost
	cfg.Traefik.DockerHost = ""
	t.Cleanup(func() { cfg.Traefik.DockerHost = prev })

	manager := &ContainerManager{}
	labels := manager.buildTraefikLabels("svc", []RouteHost{
		{Host: "web.example.com"},
		{Host: "alias.example.com", PathPrefix: "/app"},
	}, 3000, "", nil)

	if got := labels["traefik.http.services.svc.loadbalancer.server.port"]; got != "3000" {
		t.Errorf("port label = %q", got)
	}
	if got := labels["traefik.http.routers.svc.rule"]; got != "Host(`web.example.com`)" {
		t.Errorf("primary rule = %q", got)
	}
	if got := labels["traefik.http.routers.svc.service"]; got != "svc" {
		t.Errorf("primary service = %q", got)
	}
	if got := labels["traefik.http.routers.svc-1.rule"]; got != "Host(`alias.example.com`) && PathPrefix(`/app`)" {
		t.Errorf("alias rule = %q", got)
	}
	if got := labels["traefik.http.routers.svc-1.service"]; got != "svc" {
		t.Errorf("alias service = %q", got)
	}
	if got := labels["traefik.http.routers.svc.middlewares"]; got != "codedock-error-pages@file" {
		t.Errorf("expected error-pages middleware on primary router, got %q", got)
	}
	if got := labels["traefik.http.routers.svc-1.middlewares"]; got != "codedock-error-pages@file" {
		t.Errorf("expected error-pages middleware on alias router, got %q", got)
	}
	if labels["traefik.http.routers.svc-1.tls"] != "true" || labels["traefik.http.routers.svc-1.tls.certresolver"] != "letsencrypt" {
		t.Errorf("alias tls labels missing: %#v", labels)
	}

	cfg.Traefik.DockerHost = "tcp://remote-docker:2376"
	remoteLabels := manager.buildTraefikLabels("svc", []RouteHost{{Host: "web.example.com"}}, 3000, "", nil)
	if mw := remoteLabels["traefik.http.routers.svc.middlewares"]; mw != "" {
		t.Errorf("expected no local file-provider middleware for external Traefik host, got %q", mw)
	}
}

func TestBuildTraefikLabelsSkipsTLSForLoopbackHosts(t *testing.T) {
	manager := &ContainerManager{}
	labels := manager.buildTraefikLabels("svc", []RouteHost{
		{Host: "demo.127-0-0-1.sslip.io"},
	}, 80, "/", nil)

	if labels["traefik.http.routers.svc.entrypoints"] != "web" {
		t.Errorf("expected web entrypoint for loopback sslip.io host, got %#v", labels)
	}
	if _, hasTLS := labels["traefik.http.routers.svc.tls"]; hasTLS {
		t.Errorf("did not expect tls label on loopback host: %#v", labels)
	}
	if _, hasResolver := labels["traefik.http.routers.svc.tls.certresolver"]; hasResolver {
		t.Errorf("did not expect letsencrypt resolver on loopback host: %#v", labels)
	}
}

func TestBuildTraefikLabelsScopesServicePerRollout(t *testing.T) {
	manager := &ContainerManager{}
	labels := manager.buildTraefikLabels("svc", []RouteHost{
		{Host: "demo.localhost"},
	}, 80, "/", map[string]string{"codedock.rollout": "12345678-aaaa-bbbb-cccc-000000000000"})

	wantSvc := "svc-12345678"
	if got := labels["traefik.http.routers."+wantSvc+".service"]; got != wantSvc {
		t.Errorf("expected rollout-scoped router service %q, got %q (%#v)", wantSvc, got, labels)
	}
	if got := labels["traefik.http.services."+wantSvc+".loadbalancer.healthcheck.interval"]; got != "10s" {
		t.Errorf("expected 10s healthcheck interval, got %q", got)
	}
	if got := labels["traefik.http.services."+wantSvc+".loadbalancer.healthcheck.timeout"]; got != "5s" {
		t.Errorf("expected 5s healthcheck timeout, got %q", got)
	}
}

func TestIsLocalOnlyHostUsesExactAndSuffixMatching(t *testing.T) {
	local := []string{
		"localhost",
		"127.0.0.1",
		"app.localhost",
		"box.local",
		"demo.127-0-0-1.sslip.io",
		"demo.127-0-0-1.nip.io",
	}
	for _, host := range local {
		if !isLocalOnlyHost(host) {
			t.Errorf("expected %q to be local-only", host)
		}
	}

	public := []string{
		"example.com",
		"api.127-0-0-1.sslip.io.example.com",
		"app.127-0-0-1.nip.io.example.com",
		"my.local.example.com",
		"localhost.example.com",
	}
	for _, host := range public {
		if isLocalOnlyHost(host) {
			t.Errorf("expected %q NOT to be local-only", host)
		}
	}
}
