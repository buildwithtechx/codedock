package providers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestSignedS3RequestBlocksUserinfoIPv6AndRedirects(t *testing.T) {
	for _, endpoint := range []string{
		"http://x@169.254.169.254",
		"http://[fe80::1]:9000",
		"http://[::ffff:169.254.169.254]",
	} {
		_, err := signedS3Request(context.Background(), S3DestinationConfig{
			Endpoint: endpoint,
			Bucket:   "test",
		}, http.MethodHead, "", nil, "")
		if err == nil {
			t.Fatalf("expected endpoint %q to be blocked", endpoint)
		}
	}

	var followed atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		followed.Store(true)
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer redirector.Close()

	_, err := signedS3Request(context.Background(), S3DestinationConfig{
		Endpoint:        redirector.URL,
		Bucket:          "backups",
		Region:          "us-east-1",
		AccessKeyID:     "key",
		SecretAccessKey: "secret",
	}, http.MethodHead, "", nil, "")
	if err == nil {
		t.Fatal("expected 307 redirect to return error")
	}
	var s3Err *S3Error
	if !errors.As(err, &s3Err) || s3Err.Status != http.StatusTemporaryRedirect {
		t.Fatalf("expected S3Error 307, got %v", err)
	}
	if followed.Load() {
		t.Fatal("redirect must not be followed")
	}
	if !strings.Contains(err.Error(), "307") {
		t.Fatalf("unexpected error string: %v", err)
	}
}
