package monitoring

import (
	"testing"
	"time"
)

func TestAlertBackoff(t *testing.T) {
	now := time.Unix(1_000, 0)
	b := NewAlertBackoff(time.Minute, 4*time.Minute)
	b.nowFunc = func() time.Time { return now }

	if !b.Allow("svc-1") {
		t.Fatal("first alert should be allowed")
	}
	if b.Allow("svc-1") {
		t.Fatal("immediate repeat should be suppressed")
	}
	now = now.Add(61 * time.Second)
	if !b.Allow("svc-1") {
		t.Fatal("alert after 1m base backoff should be allowed")
	}
	now = now.Add(90 * time.Second)
	if b.Allow("svc-1") {
		t.Fatal("alert during 2m doubled backoff should be suppressed")
	}
	now = now.Add(60 * time.Second)
	if !b.Allow("svc-1") {
		t.Fatal("alert after 2m backoff should be allowed")
	}
	b.Reset("svc-1")
	if !b.Allow("svc-1") {
		t.Fatal("alert immediately after Reset should be allowed")
	}
}
