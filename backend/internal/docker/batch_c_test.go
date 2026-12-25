package docker

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/docker/docker/client"
)

func TestIsImmutableImageRef(t *testing.T) {
	tests := []struct {
		ref  string
		want bool
	}{
		{"", false},
		{"nginx", false},
		{"nginx:latest", false},
		{"ghcr.io/org/app:LATEST", false},
		{"localhost:5000/app", false},
		{"localhost:5000/app:latest", false},
		{"localhost:5000/app:v1.2.3", true},
		{"nginx:1.27-alpine", true},
		{"nginx@sha256:abcdef123456", true},
	}
	for _, tc := range tests {
		if got := isImmutableImageRef(tc.ref); got != tc.want {
			t.Errorf("isImmutableImageRef(%q) = %v, want %v", tc.ref, got, tc.want)
		}
	}
}

func TestStackRuntimeShouldPullService(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/images/") {
			// Pretend every requested image exists locally.
			_ = json.NewEncoder(w).Encode(map[string]any{"Id": "sha256:local"})
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	cli, err := client.NewClientWithOpts(client.WithHost(srv.URL), client.WithVersion("1.47"), client.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	rt := NewStackRuntime(cli)
	ctx := context.Background()

	cases := []struct {
		name    string
		service map[string]any
		want    bool
	}{
		{"pull_policy never skips", map[string]any{"image": "app:latest", "pull_policy": "never"}, false},
		{"pull_policy always pulls pinned", map[string]any{"image": "app:1.0.0", "pull_policy": "always"}, true},
		{"pull_policy missing skips existing latest", map[string]any{"image": "app:latest", "pull_policy": "missing"}, false},
		{"default pulls latest even if local", map[string]any{"image": "app:latest"}, true},
		{"default pulls untagged even if local", map[string]any{"image": "nginx"}, true},
		{"default skips local immutable tag", map[string]any{"image": "nginx:1.27-alpine"}, false},
		{"default skips local digest", map[string]any{"image": "nginx@sha256:abc"}, false},
		{"default skips build service", map[string]any{"build": map[string]any{"context": "."}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := rt.shouldPullService(ctx, tc.service); got != tc.want {
				t.Fatalf("shouldPullService(%v) = %v, want %v", tc.service, got, tc.want)
			}
		})
	}
}

func TestExecContainer_ContextCancelClosesHijackedConn(t *testing.T) {
	started := make(chan struct{}, 1)
	closed := make(chan struct{}, 1)
	sockPath := filepath.Join(t.TempDir(), "docker.sock")
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/exec"):
			_, _ = io.Copy(io.Discard, r.Body)
			_ = json.NewEncoder(w).Encode(map[string]string{"Id": "exec-1"})
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/start"):
			_, _ = io.Copy(io.Discard, r.Body)
			hj, ok := w.(http.Hijacker)
			if !ok {
				http.Error(w, "no hijack", http.StatusInternalServerError)
				return
			}
			conn, rw, err := hj.Hijack()
			if err != nil {
				return
			}
			defer func() {
				_ = conn.Close()
				select {
				case closed <- struct{}{}:
				default:
				}
			}()
			_, _ = rw.WriteString("HTTP/1.1 101 UPGRADED\r\nContent-Type: application/vnd.docker.raw-stream\r\nConnection: Upgrade\r\nUpgrade: tcp\r\n\r\n")
			_ = rw.Flush()
			select {
			case started <- struct{}{}:
			default:
			}
			// Block until client closes the hijacked connection.
			_, _ = bufio.NewReader(conn).ReadByte()
		default:
			http.NotFound(w, r)
		}
	})}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	cli, err := client.NewClientWithOpts(client.WithHost("unix://"+sockPath), client.WithVersion("1.47"))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go func() {
		select {
		case <-started:
			time.Sleep(50 * time.Millisecond)
			cancel()
		case <-ctx.Done():
		}
	}()

	start := time.Now()
	_, err = ExecContainer(ctx, cli, "ctr-1", []string{"sleep", "60"}, "", 1024)
	if err == nil {
		t.Fatal("expected error on canceled exec context")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled error, got: %v", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("ExecContainer hung past context cancellation: %v", time.Since(start))
	}
	select {
	case <-closed:
	case <-time.After(1 * time.Second):
		t.Fatal("server did not observe hijacked connection close")
	}
}
