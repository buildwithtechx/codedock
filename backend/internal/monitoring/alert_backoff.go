package monitoring

import (
	"sync"
	"time"
)

// AlertBackoff suppresses duplicate alerts for the same key using exponential
// backoff capped at maxDelay, preventing notification storms during flapping.
type AlertBackoff struct {
	mu      sync.Mutex
	base    time.Duration
	max     time.Duration
	entries map[string]alertBackoffEntry
	nowFunc func() time.Time
}

type alertBackoffEntry struct {
	nextAllowed time.Time
	attempts    int
}

// NewAlertBackoff creates a thread-safe backoff gate.
func NewAlertBackoff(base, max time.Duration) *AlertBackoff {
	if base <= 0 {
		base = time.Minute
	}
	if max < base {
		max = base
	}
	return &AlertBackoff{
		base:    base,
		max:     max,
		entries: make(map[string]alertBackoffEntry),
		nowFunc: time.Now,
	}
}

// Allow reports whether an alert for key may be dispatched right now.
// When allowed, it advances the exponential backoff window for subsequent calls.
func (b *AlertBackoff) Allow(key string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.nowFunc()
	entry, exists := b.entries[key]
	if exists && now.Before(entry.nextAllowed) {
		return false
	}
	delay := b.base << entry.attempts
	if delay <= 0 || delay > b.max {
		delay = b.max
	}
	b.entries[key] = alertBackoffEntry{
		nextAllowed: now.Add(delay),
		attempts:    entry.attempts + 1,
	}
	return true
}

// Reset clears the backoff window for key (e.g. after the issue resolves).
func (b *AlertBackoff) Reset(key string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.entries, key)
}
