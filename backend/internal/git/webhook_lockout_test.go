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

	// Rotating to a new short secret clears the lockout.
	rotatedShort := "new-short-secret"
	if isShortWebhookLocked(serviceID, rotatedShort) {
		t.Fatal("expected rotating deploy token to clear lockout")
	}
	recordWebhookFailure(serviceID, rotatedShort)
	if isShortWebhookLocked(serviceID, rotatedShort) {
		t.Fatal("expected first failure on rotated token not to lock")
	}

	// Long secrets (>= 32 chars) must not lock out.
	longSecret := "0123456789abcdef0123456789abcdef"
	if isShortWebhookLocked(serviceID, longSecret) {
		t.Fatal("expected strong secret (>=32 chars) not to lock")
	}
}
