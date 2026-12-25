package docker

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
)

const DefaultExecMaxBytes int64 = 1 << 20 // 1 MiB

type ExecResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

type limitedBuffer struct {
	buf   bytes.Buffer
	limit int64
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	if l.limit <= 0 {
		return l.buf.Write(p)
	}
	remaining := l.limit - int64(l.buf.Len())
	if remaining <= 0 {
		return len(p), nil
	}
	if int64(len(p)) > remaining {
		_, _ = l.buf.Write(p[:remaining])
		return len(p), nil
	}
	return l.buf.Write(p)
}

func ExecContainer(ctx context.Context, cli *client.Client, target string, cmd []string, stdin string, maxBytes int64) (*ExecResult, error) {
	if cli == nil {
		return nil, fmt.Errorf("docker client unavailable")
	}
	if strings.TrimSpace(target) == "" {
		return nil, fmt.Errorf("container target is required")
	}
	if len(cmd) == 0 {
		return nil, fmt.Errorf("command is required")
	}
	if maxBytes <= 0 {
		maxBytes = DefaultExecMaxBytes
	}

	execCfg := container.ExecOptions{
		AttachStdin:  stdin != "",
		AttachStdout: true,
		AttachStderr: true,
		Cmd:          cmd,
	}
	created, err := cli.ContainerExecCreate(ctx, target, execCfg)
	if err != nil {
		return nil, fmt.Errorf("create exec: %w", err)
	}
	attach, err := cli.ContainerExecAttach(ctx, created.ID, container.ExecAttachOptions{})
	if err != nil {
		return nil, fmt.Errorf("attach exec: %w", err)
	}
	var closeOnce sync.Once
	closeAttach := func() {
		closeOnce.Do(func() {
			attach.Close()
		})
	}
	stopClose := context.AfterFunc(ctx, closeAttach)
	defer stopClose()
	defer closeAttach()

	var stdinErrCh chan error
	if stdin != "" {
		stdinErrCh = make(chan error, 1)
		go func() {
			_, err := io.WriteString(attach.Conn, stdin)
			_ = attach.CloseWrite()
			stdinErrCh <- err
		}()
	}

	outBuf := &limitedBuffer{limit: maxBytes}
	errBuf := &limitedBuffer{limit: maxBytes}
	_, copyErr := stdcopy.StdCopy(outBuf, errBuf, attach.Reader)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, fmt.Errorf("read exec output: %w", ctxErr)
	}
	if copyErr != nil {
		return nil, fmt.Errorf("read exec output: %w", copyErr)
	}
	if stdinErrCh != nil {
		if err := <-stdinErrCh; err != nil {
			return nil, fmt.Errorf("write stdin: %w", err)
		}
	}

	inspect, err := cli.ContainerExecInspect(ctx, created.ID)
	if err != nil {
		return nil, fmt.Errorf("inspect exec: %w", err)
	}

	return &ExecResult{
		Stdout:   outBuf.buf.String(),
		Stderr:   errBuf.buf.String(),
		ExitCode: inspect.ExitCode,
	}, nil
}

// ResolveRunningContainer finds a running container ID checking candidates in order.
func ResolveRunningContainer(ctx context.Context, cli *client.Client, candidates ...string) (string, error) {
	if cli == nil {
		return "", fmt.Errorf("docker client unavailable")
	}
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		inspected, err := cli.ContainerInspect(ctx, candidate)
		if err == nil && inspected.State != nil && inspected.State.Running {
			return inspected.ID, nil
		}
	}
	return "", fmt.Errorf("no running container found")
}
