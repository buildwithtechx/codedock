package servers

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"codedock/backend/internal/ssh"
)

const hostProbeTimeout = 25 * time.Second

type HostRunner interface {
	Run(ctx context.Context, server *Server, cmd string) (string, error)
}

type sshClientProvider interface {
	GetClient(server *ssh.Server) (*ssh.Client, func(), error)
}

type defaultHostRunner struct {
	sshProvider sshClientProvider
}

func NewDefaultHostRunner(sshManager any) HostRunner {
	provider, _ := sshManager.(sshClientProvider)
	return &defaultHostRunner{sshProvider: provider}
}

func (r *defaultHostRunner) Run(ctx context.Context, server *Server, cmd string) (string, error) {
	if server == nil {
		return "", fmt.Errorf("server is required")
	}
	if server.IsLocal {
		out, err := exec.CommandContext(ctx, "sh", "-c", cmd).CombinedOutput()
		return string(out), err
	}
	if r.sshProvider == nil {
		return "", fmt.Errorf("ssh manager is not configured")
	}
	client, release, err := r.sshProvider.GetClient(toSSHServer(server))
	if err != nil {
		return "", err
	}
	defer release()
	return client.RunCommand(ctx, cmd)
}

func toSSHServer(s *Server) *ssh.Server {
	return &ssh.Server{
		ID:             s.ID,
		OrganizationID: s.OrganizationID,
		UserID:         s.UserID,
		Name:           s.Name,
		IPAddress:      s.IPAddress,
		IsLocal:        s.IsLocal,
		SSHHost:        s.SSHHost,
		SSHPort:        s.SSHPort,
		SSHUser:        s.SSHUser,
		SSHAuthMethod:  s.SSHAuthMethod,
		SSHKey:         s.SSHKey,
		SSHPrivateKey:  s.SSHPrivateKey,
		SSHPassword:    s.SSHPassword,
		SSHTransport:   s.SSHTransport,
		SSHJumpHost:    s.SSHJumpHost,
	}
}

const componentProbeScript = `echo "===DOCKER_CLI==="
command -v docker >/dev/null 2>&1 && echo "present" || echo "missing"
echo "===DOCKER_VERSION==="
docker version --format '{{.Server.Version}}' 2>/dev/null || true
echo "===DOCKER_HEALTH==="
docker info >/dev/null 2>&1 && echo "ok" || echo "fail"
echo "===TRAEFIK_IMAGE==="
docker ps -a --filter "name=traefik" --format '{{.Image}}' 2>/dev/null || true
echo "===TRAEFIK_STATE==="
docker ps --filter "name=traefik" --filter "status=running" --format '{{.State}}' 2>/dev/null || true
echo "===GIT_VERSION==="
git --version 2>/dev/null || true
echo "===NIXPACKS_VERSION==="
nixpacks --version 2>/dev/null || true
echo "===SSH_VERSION==="
ssh -V 2>&1 || true
`

const portScanScript = `if command -v ss >/dev/null 2>&1; then
  echo "===FORMAT:SS==="
  ss -tlnpH 2>/dev/null || ss -tlnH 2>/dev/null || true
elif command -v netstat >/dev/null 2>&1; then
  echo "===FORMAT:NETSTAT==="
  netstat -tlnp 2>/dev/null || netstat -tln 2>/dev/null || true
else
  echo "===FORMAT:NONE==="
fi
`

func probeComponents(ctx context.Context, runner HostRunner, server *Server) ([]ServerComponentStatus, error) {
	probeCtx, cancel := context.WithTimeout(ctx, hostProbeTimeout)
	defer cancel()
	out, err := runner.Run(probeCtx, server, componentProbeScript)
	if err != nil {
		if probeCtx.Err() != nil {
			return nil, probeCtx.Err()
		}
		return nil, err
	}
	return parseComponentProbe(out, server), nil
}

func parseSections(output string) map[string]string {
	sections := make(map[string]string)
	var currentKey string
	var buf []string
	flush := func() {
		if currentKey != "" {
			sections[currentKey] = strings.TrimSpace(strings.Join(buf, "\n"))
		}
		buf = nil
	}
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "===") && strings.HasSuffix(trimmed, "===") && len(trimmed) > 6 {
			flush()
			currentKey = strings.TrimSuffix(strings.TrimPrefix(trimmed, "==="), "===")
			continue
		}
		if currentKey != "" {
			buf = append(buf, line)
		}
	}
	flush()
	return sections
}

func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func parseComponentProbe(output string, server *Server) []ServerComponentStatus {
	sec := parseSections(output)

	dockerPresent := firstLine(sec["DOCKER_CLI"]) == "present"
	dockerVersion := firstLine(sec["DOCKER_VERSION"])
	dockerHealthy := dockerPresent && firstLine(sec["DOCKER_HEALTH"]) == "ok"
	dockerMsg := "Docker CLI not found on host"
	if dockerHealthy {
		dockerMsg = "Docker daemon responding"
	} else if dockerPresent {
		dockerMsg = "Docker CLI installed, daemon unreachable"
	}

	traefikImage := firstLine(sec["TRAEFIK_IMAGE"])
	traefikRunning := strings.EqualFold(firstLine(sec["TRAEFIK_STATE"]), "running")
	traefikInstalled := traefikImage != ""
	traefikVersion := extractImageTag(traefikImage)
	traefikMsg := "Traefik container not detected"
	if traefikRunning {
		traefikMsg = "Traefik container running (" + traefikImage + ")"
	} else if traefikInstalled {
		traefikMsg = "Traefik container present but not running"
	}

	gitRaw := firstLine(sec["GIT_VERSION"])
	gitInstalled := gitRaw != ""
	gitVersion := strings.TrimSpace(strings.TrimPrefix(gitRaw, "git version"))
	gitMsg := "Git CLI not found on host"
	if gitInstalled {
		gitMsg = "Git CLI available"
	}

	nixpacksRaw := firstLine(sec["NIXPACKS_VERSION"])
	nixpacksInstalled := nixpacksRaw != ""
	nixpacksVersion := strings.TrimSpace(strings.TrimPrefix(nixpacksRaw, "nixpacks"))
	nixpacksMsg := "Nixpacks CLI not installed on host (falls back to Dockerfile builder)"
	if nixpacksInstalled {
		nixpacksMsg = "Nixpacks CLI available"
	}

	sshRaw := firstLine(sec["SSH_VERSION"])
	sshVersion := sshRaw
	if idx := strings.Index(sshRaw, ","); idx > 0 {
		sshVersion = strings.TrimSpace(sshRaw[:idx])
	}
	// If probeComponents ran and returned, the SSH runner connection itself succeeded.
	sshHealthy := true
	sshMsg := "Host reachable via local control plane"
	if !server.IsLocal {
		sshMsg = "Host reachable over SSH"
	}

	return []ServerComponentStatus{
		{
			Name:        "docker",
			Label:       "Docker Engine",
			Description: "Container runtime and orchestration daemon",
			Installable: true,
			Installed:   dockerPresent,
			Version:     dockerVersion,
			Healthy:     dockerHealthy,
			Message:     dockerMsg,
		},
		{
			Name:        "traefik",
			Label:       "Traefik Edge Router",
			Description: "High-performance reverse proxy and SSL terminator",
			Installable: true,
			Installed:   traefikInstalled,
			Version:     traefikVersion,
			Healthy:     traefikRunning,
			Message:     traefikMsg,
		},
		{
			Name:        "git",
			Label:       "Git Source Control",
			Description: "Version control tooling for build repo fetching",
			Installable: true,
			Installed:   gitInstalled,
			Version:     gitVersion,
			Healthy:     gitInstalled,
			Message:     gitMsg,
		},
		{
			Name:        "nixpacks",
			Label:       "Nixpacks App Builder",
			Description: "Zero-configuration multi-language runtime generator",
			Installable: true,
			Installed:   nixpacksInstalled,
			Version:     nixpacksVersion,
			Healthy:     nixpacksInstalled,
			Message:     nixpacksMsg,
		},
		{
			Name:        "ssh-bridge",
			Label:       "SSH Control Bridge",
			Description: "Remote command execution and telemetry pipe",
			Installable: false,
			Installed:   sshVersion != "" || server.IsLocal,
			Version:     sshVersion,
			Healthy:     sshHealthy,
			Message:     sshMsg,
		},
	}
}

func extractImageTag(image string) string {
	image = strings.TrimSpace(image)
	if image == "" {
		return ""
	}
	if at := strings.Index(image, "@"); at > 0 {
		return image[at+1:]
	}
	lastSlash := strings.LastIndex(image, "/")
	lastColon := strings.LastIndex(image, ":")
	if lastColon > lastSlash {
		return image[lastColon+1:]
	}
	return "latest"
}

func probeListeningPorts(ctx context.Context, runner HostRunner, server *Server) ([]ServerListener, error) {
	probeCtx, cancel := context.WithTimeout(ctx, hostProbeTimeout)
	defer cancel()
	out, err := runner.Run(probeCtx, server, portScanScript)
	if err != nil {
		return nil, err
	}
	return parsePortScanOutput(out), nil
}

var ssProcessRE = regexp.MustCompile(`"([^"]+)"`)

func parsePortScanOutput(output string) []ServerListener {
	sec := parseSections(output)
	seen := make(map[string]ServerListener)

	if raw, ok := sec["FORMAT:SS"]; ok {
		for _, line := range strings.Split(raw, "\n") {
			fields := strings.Fields(line)
			if len(fields) < 4 {
				continue
			}
			localAddr := fields[3]
			host, port := splitHostPortLoose(localAddr)
			if port <= 0 {
				continue
			}
			proc := ""
			if len(fields) >= 6 {
				if m := ssProcessRE.FindStringSubmatch(strings.Join(fields[5:], " ")); len(m) == 2 {
					proc = m[1]
				}
			}
			listener := ServerListener{
				Port:     port,
				Protocol: "tcp",
				State:    strings.ToUpper(fields[0]),
				Exposed:  isExposedBindHost(host),
				Process:  proc,
			}
			mergeListener(seen, listener)
		}
	} else if raw, ok := sec["FORMAT:NETSTAT"]; ok {
		for _, line := range strings.Split(raw, "\n") {
			fields := strings.Fields(line)
			if len(fields) < 6 || !strings.HasPrefix(strings.ToLower(fields[0]), "tcp") {
				continue
			}
			host, port := splitHostPortLoose(fields[3])
			if port <= 0 {
				continue
			}
			proc := ""
			if len(fields) >= 7 && fields[6] != "-" {
				proc = fields[6]
				if slash := strings.Index(proc, "/"); slash >= 0 && slash+1 < len(proc) {
					proc = proc[slash+1:]
				}
			}
			listener := ServerListener{
				Port:     port,
				Protocol: "tcp",
				State:    strings.ToUpper(fields[5]),
				Exposed:  isExposedBindHost(host),
				Process:  proc,
			}
			mergeListener(seen, listener)
		}
	}

	result := make([]ServerListener, 0, len(seen))
	for _, l := range seen {
		result = append(result, l)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Port != result[j].Port {
			return result[i].Port < result[j].Port
		}
		return result[i].Process < result[j].Process
	})
	return result
}

func mergeListener(seen map[string]ServerListener, l ServerListener) {
	key := fmt.Sprintf("%s:%d", l.Protocol, l.Port)
	existing, ok := seen[key]
	if !ok {
		seen[key] = l
		return
	}
	if l.Exposed {
		existing.Exposed = true
	}
	if existing.Process == "" && l.Process != "" {
		existing.Process = l.Process
	}
	seen[key] = existing
}

func splitHostPortLoose(addr string) (string, int) {
	idx := strings.LastIndex(addr, ":")
	if idx < 0 || idx+1 >= len(addr) {
		return "", 0
	}
	port, err := strconv.Atoi(addr[idx+1:])
	if err != nil || port <= 0 || port > 65535 {
		return "", 0
	}
	host := strings.TrimSpace(addr[:idx])
	host = strings.TrimPrefix(host, "[")
	host = strings.TrimSuffix(host, "]")
	if pct := strings.Index(host, "%"); pct > 0 {
		host = host[:pct]
	}
	return host, port
}

func isExposedBindHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" || h == "0.0.0.0" || h == "*" || h == "::" {
		return true
	}
	if h == "localhost" || h == "::1" || strings.HasPrefix(h, "127.") {
		return false
	}
	return true
}
