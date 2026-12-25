package storage

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestValidateS3EndpointBlocksMetadataAndLinkLocal(t *testing.T) {
	blocked := []string{
		"http://169.254.169.254/latest/meta-data",
		"169.254.170.2:80",
		"http://0.0.0.0:9000",
		"http://[fe80::1]:9000",
		"[fe80::1]:9000",
		"fe80::1",
		"http://user@169.254.169.254",
		"http://user:pass@127.0.0.1:9000",
		"user@169.254.169.254",
		"http://[::ffff:169.254.169.254]:80",
		"http://[fd00:ec2::254]/latest/meta-data",
	}
	for _, target := range blocked {
		if err := ValidateS3Endpoint(target); err == nil {
			t.Fatalf("expected %q to be blocked", target)
		}
	}
	allowed := []string{
		"http://127.0.0.1:9000",
		"http://[::1]:9000",
	}
	for _, target := range allowed {
		if err := ValidateS3Endpoint(target); err != nil {
			t.Fatalf("expected loopback endpoint %q allowed for local/tests, got: %v", target, err)
		}
	}
}

func TestParseAndValidateS3EndpointRejectsUserinfoAndBadSchemes(t *testing.T) {
	blocked := []string{
		"http://user@169.254.169.254",
		"http://user@127.0.0.1:9000",
		"http://[fe80::1]:9000",
		"file:///etc/passwd",
		"ftp://127.0.0.1:21",
		"",
	}
	for _, target := range blocked {
		if _, err := ParseAndValidateS3Endpoint(target); err == nil {
			t.Fatalf("expected %q to be rejected", target)
		}
	}
	u, err := ParseAndValidateS3Endpoint("http://127.0.0.1:9000")
	if err != nil {
		t.Fatalf("unexpected error for valid loopback URL: %v", err)
	}
	if u.Host != "127.0.0.1:9000" {
		t.Fatalf("unexpected host: %q", u.Host)
	}
}

func TestSafeOutboundDialContextPinsIPAndFailsClosed(t *testing.T) {
	// Fail closed on DNS lookup error.
	dialFail := safeOutboundDialContextWithLookup(&net.Dialer{}, func(context.Context, string) ([]net.IPAddr, error) {
		return nil, errors.New("dns failure")
	})
	if _, err := dialFail(context.Background(), "tcp", "example.test:80"); err == nil {
		t.Fatal("expected dial to fail closed on DNS error")
	}

	// Reject metadata IP returned by DNS inside DialContext.
	dialMeta := safeOutboundDialContextWithLookup(&net.Dialer{}, func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("169.254.169.254")}}, nil
	})
	if _, err := dialMeta(context.Background(), "tcp", "rebind.test:80"); err == nil {
		t.Fatal("expected dial to reject resolved metadata IP")
	}

	// Pin validated IP on single lookup even if a subsequent lookup would return metadata.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err == nil {
			_ = conn.Close()
		}
	}()
	var calls atomic.Int32
	dialPinned := safeOutboundDialContextWithLookup(&net.Dialer{}, func(context.Context, string) ([]net.IPAddr, error) {
		if calls.Add(1) == 1 {
			return []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}, nil
		}
		return []net.IPAddr{{IP: net.ParseIP("169.254.169.254")}}, nil
	})
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	conn, err := dialPinned(context.Background(), "tcp", net.JoinHostPort("rebind.test", port))
	if err != nil {
		t.Fatalf("expected pinned dial to succeed: %v", err)
	}
	_ = conn.Close()
	if calls.Load() != 1 {
		t.Fatalf("expected exactly 1 DNS lookup per dial, got %d", calls.Load())
	}
}

func TestSignedS3RequestRejectsRedirectsWithoutFollowing(t *testing.T) {
	var followed atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		followed.Store(true)
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	for _, status := range []int{http.StatusMovedPermanently, http.StatusTemporaryRedirect, http.StatusFound} {
		redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.URL, status)
		}))
		dest := &S3Destination{
			Endpoint:        redirector.URL,
			Bucket:          "backups",
			Region:          "us-east-1",
			AccessKeyID:     "key",
			SecretAccessKey: "secret",
		}
		_, err := signedS3Request(context.Background(), dest, http.MethodPut, "dump.sql", []byte("data"), "application/octet-stream")
		redirector.Close()
		if err == nil {
			t.Fatalf("expected redirect status %d to return error", status)
		}
		var s3Err *S3Error
		if !errors.As(err, &s3Err) || s3Err.Status != status {
			t.Fatalf("expected S3Error with status %d, got %v", status, err)
		}
		if followed.Load() {
			t.Fatalf("redirect status %d must not be followed", status)
		}
	}

	// Verify userinfo URL rejected before request.
	_, err := signedS3Request(context.Background(), &S3Destination{
		Endpoint: "http://user@169.254.169.254",
		Bucket:   "backups",
	}, http.MethodHead, "", nil, "")
	if err == nil || !strings.Contains(err.Error(), "userinfo") {
		t.Fatalf("expected userinfo rejection, got %v", err)
	}
}
