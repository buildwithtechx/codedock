package apps

import (
	"strings"
	"testing"
)

func TestFilterLogWindow(t *testing.T) {
	raw := strings.Join([]string{
		"2026-12-25T09:00:00Z boot",
		"2026-12-25T09:05:00Z ready",
		"2026-12-25T09:10:00Z crash",
	}, "\n")

	res := filterLogWindow(raw, "2026-12-25T09:01:00Z", "2026-12-25T09:09:00Z")
	if !res.Truncated {
		t.Fatal("expected truncated=true")
	}
	if res.Logs != "2026-12-25T09:05:00Z ready" {
		t.Fatalf("unexpected logs: %q", res.Logs)
	}
	if res.FirstTimestamp != "2026-12-25T09:05:00Z" || res.LastTimestamp != "2026-12-25T09:05:00Z" {
		t.Fatalf("unexpected bounds: %s .. %s", res.FirstTimestamp, res.LastTimestamp)
	}
}
