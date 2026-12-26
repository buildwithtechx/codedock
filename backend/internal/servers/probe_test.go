package servers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

type fakeHostRunner struct {
	output string
	err    error
	last   string
}

func (f *fakeHostRunner) Run(_ context.Context, _ *Server, cmd string) (string, error) {
	f.last = cmd
	return f.output, f.err
}

type fakeComponentService struct {
	Service
	server *Server
}

func (f fakeComponentService) GetServer(_ context.Context, id, _ string) (*Server, error) {
	if f.server != nil && f.server.ID == id {
		return f.server, nil
	}
	return nil, nil
}

func TestParseComponentProbeFullAndMissing(t *testing.T) {
	full := `===DOCKER_CLI===
present
===DOCKER_VERSION===
27.5.1
===DOCKER_HEALTH===
ok
===TRAEFIK_IMAGE===
traefik:v3.8
===TRAEFIK_STATE===
running
===GIT_VERSION===
git version 2.47.1
===NIXPACKS_VERSION===
nixpacks 1.32.0
===SSH_VERSION===
OpenSSH_9.9p1 Ubuntu-3ubuntu1, OpenSSL 3.0.13 30 Jan 2024
`
	got := parseComponentProbe(full, &Server{ID: "s1", IsLocal: false})
	byName := map[string]ServerComponentStatus{}
	for _, c := range got {
		byName[c.Name] = c
	}
	if !byName["docker"].Installed || !byName["docker"].Healthy || byName["docker"].Version != "27.5.1" {
		t.Fatalf("unexpected docker status: %+v", byName["docker"])
	}
	if !byName["traefik"].Installed || !byName["traefik"].Healthy || byName["traefik"].Version != "v3.8" {
		t.Fatalf("unexpected traefik status: %+v", byName["traefik"])
	}
	if !byName["git"].Installed || byName["git"].Version != "2.47.1" {
		t.Fatalf("unexpected git status: %+v", byName["git"])
	}
	if !byName["nixpacks"].Installed || byName["nixpacks"].Version != "1.32.0" {
		t.Fatalf("unexpected nixpacks status: %+v", byName["nixpacks"])
	}
	if !byName["ssh-bridge"].Healthy || byName["ssh-bridge"].Version != "OpenSSH_9.9p1 Ubuntu-3ubuntu1" {
		t.Fatalf("unexpected ssh status: %+v", byName["ssh-bridge"])
	}

	missing := `===DOCKER_CLI===
missing
===DOCKER_VERSION===
===DOCKER_HEALTH===
fail
===TRAEFIK_IMAGE===
===TRAEFIK_STATE===
===GIT_VERSION===
===NIXPACKS_VERSION===
===SSH_VERSION===
`
	gotMissing := parseComponentProbe(missing, &Server{ID: "s2", IsLocal: false})
	if len(gotMissing) != 5 {
		t.Fatalf("expected 5 component statuses, got %d", len(gotMissing))
	}
	missingByName := map[string]ServerComponentStatus{}
	for _, c := range gotMissing {
		missingByName[c.Name] = c
	}
	for _, name := range []string{"docker", "traefik", "git", "nixpacks"} {
		c, ok := missingByName[name]
		if !ok {
			t.Fatalf("missing expected component %q", name)
		}
		if c.Installed || c.Healthy || c.Version != "" {
			t.Fatalf("expected missing component %s to be false/empty, got %+v", name, c)
		}
	}
	if !missingByName["ssh-bridge"].Healthy {
		t.Fatalf("expected ssh-bridge healthy after successful probe connection, got %+v", missingByName["ssh-bridge"])
	}
	if missingByName["ssh-bridge"].Installed || missingByName["ssh-bridge"].Version != "" {
		t.Fatalf("expected ssh client tool absent when SSH_VERSION empty, got %+v", missingByName["ssh-bridge"])
	}
}

func TestParsePortScanOutputSS(t *testing.T) {
	out := `===FORMAT:SS===
LISTEN 0 4096 0.0.0.0:80 0.0.0.0:* users:(("traefik",pid=100,fd=7))
LISTEN 0 4096 [::]:443 [::]:* users:(("traefik",pid=100,fd=8))
LISTEN 0 4096 127.0.0.1:8082 0.0.0.0:* users:(("traefik",pid=100,fd=9))
LISTEN 0 4096 [::1]:5433 [::]:* users:(("postgres",pid=200,fd=5))
LISTEN 0 128 0.0.0.0:22 0.0.0.0:*
`
	listeners := parsePortScanOutput(out)
	if len(listeners) != 5 {
		t.Fatalf("expected 5 listeners, got %d: %+v", len(listeners), listeners)
	}
	byPort := map[int]ServerListener{}
	for _, l := range listeners {
		byPort[l.Port] = l
	}
	if !byPort[80].Exposed || byPort[80].Process != "traefik" {
		t.Fatalf("unexpected port 80: %+v", byPort[80])
	}
	if !byPort[443].Exposed || byPort[443].Process != "traefik" {
		t.Fatalf("unexpected port 443: %+v", byPort[443])
	}
	if byPort[8082].Exposed {
		t.Fatalf("expected loopback port 8082 not exposed: %+v", byPort[8082])
	}
	if byPort[5433].Exposed || byPort[5433].Process != "postgres" {
		t.Fatalf("unexpected port 5433: %+v", byPort[5433])
	}
	if !byPort[22].Exposed || byPort[22].Process != "" {
		t.Fatalf("unexpected port 22: %+v", byPort[22])
	}
}

type dispatchHostRunner struct {
	last string
}

func (f *dispatchHostRunner) Run(_ context.Context, _ *Server, cmd string) (string, error) {
	f.last = cmd
	if cmd == componentProbeScript {
		return "===DOCKER_CLI===\npresent\n===DOCKER_VERSION===\n28.0.0\n===DOCKER_HEALTH===\nok\n", nil
	}
	if cmd == portScanScript {
		return "===FORMAT:SS===\nLISTEN 0 4096 0.0.0.0:8080 0.0.0.0:* users:((\"codedockd\",pid=1,fd=3))\n", nil
	}
	return "", nil
}

func TestGetComponentsAndScanPortsHandlersUseHostRunner(t *testing.T) {
	srv := &Server{ID: "srv-1", IsLocal: false, Status: ServerStatusOnline}
	h := NewHandler(fakeComponentService{server: srv}, nil)
	runner := &dispatchHostRunner{}
	h.SetHostRunner(runner)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/servers/srv-1/components", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("srv-1")
	c.Set("user", struct{ UserID string }{UserID: "u-1"})
	if err := h.GetComponents(c); err != nil {
		t.Fatal(err)
	}
	if runner.last != componentProbeScript {
		t.Fatalf("expected component probe script to run")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var compResp struct {
		Data []ServerComponentStatus `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &compResp); err != nil {
		t.Fatal(err)
	}
	if len(compResp.Data) == 0 || compResp.Data[0].Version != "28.0.0" {
		t.Fatalf("expected probed docker version 28.0.0, got %+v", compResp.Data)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/api/servers/srv-1/scan-ports", nil)
	rec2 := httptest.NewRecorder()
	c2 := e.NewContext(req2, rec2)
	c2.SetParamNames("id")
	c2.SetParamValues("srv-1")
	c2.Set("user", struct{ UserID string }{UserID: "u-1"})
	if err := h.ScanPorts(c2); err != nil {
		t.Fatal(err)
	}
	if runner.last != portScanScript {
		t.Fatalf("expected port scan script to run")
	}
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec2.Code, rec2.Body.String())
	}
	var portResp struct {
		Data ServerPortScanResult `json:"data"`
	}
	if err := json.Unmarshal(rec2.Body.Bytes(), &portResp); err != nil {
		t.Fatal(err)
	}
	if !portResp.Data.Scanned || len(portResp.Data.Listeners) != 1 || portResp.Data.Listeners[0].Port != 8080 {
		t.Fatalf("expected probed listener on 8080, got %+v", portResp.Data)
	}
}
