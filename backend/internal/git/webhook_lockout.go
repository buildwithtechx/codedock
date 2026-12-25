package git

import (
	"crypto/subtle"
	"sync"
)

const (
	shortWebhookSecretMinLen    = 32
	shortWebhookMaxFailedTrials = 30
)

var webhookFailureGuard = struct {
	mu     sync.Mutex
	counts map[string]int
}{
	counts: make(map[string]int),
}

// isShortWebhookLocked reports whether a service's manual webhook secret (<32 chars)
// has been locked out after reaching 30 failed deliveries.
func isShortWebhookLocked(serviceID, secret string) bool {
	if len(secret) >= shortWebhookSecretMinLen {
		return false
	}
	webhookFailureGuard.mu.Lock()
	defer webhookFailureGuard.mu.Unlock()
	return webhookFailureGuard.counts[serviceID] >= shortWebhookMaxFailedTrials
}

func recordWebhookFailure(serviceID, secret string) {
	if len(secret) >= shortWebhookSecretMinLen {
		return
	}
	webhookFailureGuard.mu.Lock()
	webhookFailureGuard.counts[serviceID]++
	webhookFailureGuard.mu.Unlock()
}

func constantTimeTokenMatch(provided, expected string) bool {
	if expected == "" || provided == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

func resetWebhookFailures(serviceID string) {
	webhookFailureGuard.mu.Lock()
	delete(webhookFailureGuard.counts, serviceID)
	webhookFailureGuard.mu.Unlock()
}
