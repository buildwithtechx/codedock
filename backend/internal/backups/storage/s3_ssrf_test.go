package storage

import "testing"

func TestValidateS3EndpointBlocksMetadataAndLinkLocal(t *testing.T) {
	blocked := []string{
		"http://169.254.169.254/latest/meta-data",
		"169.254.170.2:80",
		"http://0.0.0.0:9000",
		"http://[fe80::1]:9000",
	}
	for _, target := range blocked {
		if err := ValidateS3Endpoint(target); err == nil {
			t.Fatalf("expected %q to be blocked", target)
		}
	}
	if err := ValidateS3Endpoint("http://127.0.0.1:9000"); err != nil {
		t.Fatalf("expected loopback MinIO endpoint allowed for local/tests, got: %v", err)
	}
}
