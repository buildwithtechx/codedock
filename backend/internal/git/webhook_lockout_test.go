package git

import "testing"

func TestShortWebhookLockout(t *testing.T) {
	serviceID := "svc-lockout-test"
	shortSecret := "short-secret"
	resetWebhookFailures(serviceID)
	t.Cleanup(func() { resetWebhookFailures(serviceID) })

	for i := 0; i < shortWebhookMaxFailedTrials-1; i++ {
		recordWebhookFailure(serviceID, shortSecret)
		if isShortWebhookLocked(serviceID, shortSecret) {
			t.Fatalf("locked too early at attempt %d", i+1)
		}
	}
	recordWebhookFailure(serviceID, shortSecret)
	if !isShortWebhookLocked(serviceID, shortSecret) {
		t.Fatal("expected short webhook secret to lock after 30 failures")
	}

	// Long secrets (>= 32 chars) must not lock out.
	longSecret := "0123456789abcdef0123456789abcdef"
	if isShortWebhookLocked(serviceID, longSecret) {
		t.Fatal("expected strong secret (>=32 chars) not to lock")
	}
}
