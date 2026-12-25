package managed

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"codedock/backend/internal/ssh"
)

var (
	validUnitIDRe   = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
	validEnvKeyRe   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	allowedPolicies = map[string]bool{"no": true, "on-failure": true, "always": true}
	allowedActions  = map[string]bool{"start": true, "stop": true, "restart": true, "delete": true}
)

// RemoteWorkloadExecutor runs systemd operations for managed workloads on a target server.
type RemoteWorkloadExecutor interface {
	Install(ctx context.Context, server *ssh.Server, unitName, unitContent, envContent string) error
	Control(ctx context.Context, server *ssh.Server, unitName, action string) error
	Status(ctx context.Context, server *ssh.Server, unitName string) (string, error)
	Logs(ctx context.Context, server *ssh.Server, unitName string, tail int) (string, bool, error)
}

func workloadUnitName(id string) (string, error) {
	if !validUnitIDRe.MatchString(id) {
		return "", fmt.Errorf("invalid workload id %q", id)
	}
	return "codedock-workload-" + strings.ToLower(id) + ".service", nil
}

func normalizeRestartPolicy(policy string) string {
	p := strings.ToLower(strings.TrimSpace(policy))
	if allowedPolicies[p] {
		return p
	}
	return "on-failure"
}

func sanitizeSingleLine(value, field string) (string, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return "", fmt.Errorf("%s is required", field)
	}
	if strings.ContainsAny(v, "\r\n\x00") {
		return "", fmt.Errorf("%s must not contain newlines or null bytes", field)
	}
	return v, nil
}

func renderSystemdUnit(name, unitName, command, workingDir, restartPolicy, envFile string) (string, error) {
	safeName, err := sanitizeSingleLine(name, "name")
	if err != nil {
		return "", err
	}
	safeCmd, err := sanitizeSingleLine(command, "command")
	if err != nil {
		return "", err
	}
	dir := strings.TrimSpace(workingDir)
	if dir == "" {
		dir = "/root"
	}
	if strings.ContainsAny(dir, "\r\n\x00") || !strings.HasPrefix(dir, "/") {
		return "", fmt.Errorf("workingDirectory must be an absolute path")
	}
	policy := normalizeRestartPolicy(restartPolicy)
	// Wrap in /bin/sh -c with single-quote escaping so flags and pipelines work safely.
	execStart := "/bin/sh -c " + ssh.ShellQuote(safeCmd)
	var b strings.Builder
	b.WriteString("[Unit]\n")
	b.WriteString("Description=CodeDock Managed Workload: " + safeName + "\n")
	b.WriteString("After=network.target\n\n")
	b.WriteString("[Service]\n")
	b.WriteString("Type=simple\n")
	b.WriteString("WorkingDirectory=" + dir + "\n")
	if envFile != "" {
		b.WriteString("EnvironmentFile=-" + envFile + "\n")
	}
	b.WriteString("ExecStart=" + execStart + "\n")
	b.WriteString("Restart=" + policy + "\n")
	b.WriteString("RestartSec=5\n")
	b.WriteString("SyslogIdentifier=" + strings.TrimSuffix(unitName, ".service") + "\n\n")
	b.WriteString("[Install]\n")
	b.WriteString("WantedBy=multi-user.target\n")
	return b.String(), nil
}

func renderEnvFile(entries []string) (string, error) {
	var b strings.Builder
	for _, raw := range entries {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.ContainsAny(line, "\r\n\x00") {
			return "", fmt.Errorf("environment entries must not contain newlines")
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			return "", fmt.Errorf("environment entry must be KEY=VALUE")
		}
		key := strings.TrimSpace(line[:idx])
		val := line[idx+1:]
		if !validEnvKeyRe.MatchString(key) {
			return "", fmt.Errorf("invalid environment variable name %q", key)
		}
		escaped := strings.ReplaceAll(val, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, `"`, `\"`)
		b.WriteString(key + `="` + escaped + "\"\n")
	}
	return b.String(), nil
}

func envFilePath(unitName string) string {
	return "/etc/codedock/workloads/" + strings.TrimSuffix(unitName, ".service") + ".env"
}

func unitFilePath(unitName string) string {
	return "/etc/systemd/system/" + unitName
}

// SSHWorkloadExecutor manages systemd units and journalctl logs over SSHManager.
type SSHWorkloadExecutor struct {
	ssh *ssh.SSHManager
}

func NewSSHWorkloadExecutor(manager *ssh.SSHManager) *SSHWorkloadExecutor {
	return &SSHWorkloadExecutor{ssh: manager}
}

func (e *SSHWorkloadExecutor) withClient(server *ssh.Server, fn func(*ssh.Client) error) error {
	if e == nil || e.ssh == nil {
		return fmt.Errorf("ssh manager is not configured")
	}
	client, release, err := e.ssh.GetClient(server)
	if err != nil {
		return err
	}
	defer release()
	return fn(client)
}

func (e *SSHWorkloadExecutor) Install(ctx context.Context, server *ssh.Server, unitName, unitContent, envContent string) error {
	unitPath := unitFilePath(unitName)
	envPath := envFilePath(unitName)
	return e.withClient(server, func(c *ssh.Client) error {
		mkdirCmd := c.RootCommand("install -d -m 700 /etc/codedock/workloads")
		if _, err := c.RunCommand(ctx, mkdirCmd); err != nil {
			return fmt.Errorf("create workloads env dir: %w", err)
		}
		writeEnv := c.RootCommand("sh -c " + ssh.ShellQuote("umask 077; cat > "+ssh.ShellQuote(envPath)))
		if _, err := c.RunWithInput(ctx, writeEnv, strings.NewReader(envContent)); err != nil {
			return fmt.Errorf("write workload env file: %w", err)
		}
		writeUnit := c.RootCommand("sh -c " + ssh.ShellQuote("umask 022; cat > "+ssh.ShellQuote(unitPath)))
		if _, err := c.RunWithInput(ctx, writeUnit, strings.NewReader(unitContent)); err != nil {
			return fmt.Errorf("write systemd unit: %w", err)
		}
		if _, err := c.RunCommand(ctx, c.RootCommand("systemctl daemon-reload")); err != nil {
			return fmt.Errorf("systemctl daemon-reload: %w", err)
		}
		return nil
	})
}

func (e *SSHWorkloadExecutor) Control(ctx context.Context, server *ssh.Server, unitName, action string) error {
	if !allowedActions[action] {
		return fmt.Errorf("unsupported workload action %q", action)
	}
	quoted := ssh.ShellQuote(unitName)
	return e.withClient(server, func(c *ssh.Client) error {
		if action == "delete" {
			cmd := strings.Join([]string{
				"systemctl stop " + quoted + " 2>/dev/null || true",
				"systemctl disable " + quoted + " 2>/dev/null || true",
				"rm -f " + ssh.ShellQuote(unitFilePath(unitName)) + " " + ssh.ShellQuote(envFilePath(unitName)),
				"systemctl daemon-reload",
			}, "; ")
			_, err := c.RunCommand(ctx, c.RootCommand("sh -c "+ssh.ShellQuote(cmd)))
			return err
		}
		_, err := c.RunCommand(ctx, c.RootCommand("systemctl "+action+" "+quoted))
		return err
	})
}

func (e *SSHWorkloadExecutor) Status(ctx context.Context, server *ssh.Server, unitName string) (string, error) {
	var state string
	err := e.withClient(server, func(c *ssh.Client) error {
		out, err := c.RunCommand(ctx, c.RootCommand("systemctl is-active "+ssh.ShellQuote(unitName)+" || true"))
		if err != nil {
			return err
		}
		switch strings.TrimSpace(out) {
		case "active":
			state = "running"
		case "failed":
			state = "failed"
		default:
			state = "stopped"
		}
		return nil
	})
	return state, err
}

func (e *SSHWorkloadExecutor) Logs(ctx context.Context, server *ssh.Server, unitName string, tail int) (string, bool, error) {
	if tail <= 0 {
		tail = 100
	}
	if tail > 1000 {
		tail = 1000
	}
	var out string
	err := e.withClient(server, func(c *ssh.Client) error {
		cmd := c.RootCommand("journalctl -u " + ssh.ShellQuote(unitName) + " -n " + strconv.Itoa(tail+1) + " --no-pager -o short-iso")
		res, err := c.RunCommand(ctx, cmd)
		out = res
		return err
	})
	if err != nil {
		return "", false, err
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) > tail {
		return strings.Join(lines[len(lines)-tail:], "\n"), true, nil
	}
	return strings.TrimRight(out, "\n"), false, nil
}
