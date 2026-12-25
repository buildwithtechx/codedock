package git

import (
	"crypto/sha256"
	"crypto/subtle"
	"sync"
)

const (
	shortWebhookSecretMinLen    = 32
	shortWebhookMaxFailedTrials = 30
)

type webhookFailureEntry struct {
	secretHash [sha256.Size]byte
	count      int
}

var webhookFailureGuard = struct {
	mu     sync.Mutex
	counts map[string]webhookFailureEntry
}{
	counts: make(map[string]webhookFailureEntry),
}

// isShortWebhookLocked reports whether a service's manual webhook secret (<32 chars)
// has been locked out after reaching 30 failed deliveries. Rotating the secret clears
// the lockout automatically because failures are scoped to the secret hash.
func isShortWebhookLocked(serviceID, secret string) bool {
	if len(secret) >= shortWebhookSecretMinLen {
		return false
	}
	hash := sha256.Sum256([]byte(secret))
	webhookFailureGuard.mu.Lock()
	defer webhookFailureGuard.mu.Unlock()
	entry, ok := webhookFailureGuard.counts[serviceID]
	if !ok || entry.secretHash != hash {
		return false
	}
	return entry.count >= shortWebhookMaxFailedTrials
}

func recordWebhookFailure(serviceID, secret string) {
	if len(secret) >= shortWebhookSecretMinLen {
		return
	}
	hash := sha256.Sum256([]byte(secret))
	webhookFailureGuard.mu.Lock()
	entry := webhookFailureGuard.counts[serviceID]
	if entry.secretHash != hash {
		entry = webhookFailureEntry{secretHash: hash}
	}
	entry.count++
	webhookFailureGuard.counts[serviceID] = entry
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
