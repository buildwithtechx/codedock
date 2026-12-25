package support

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"strings"
	"time"
)

// MessageDeliverer delivers a single claimed support outbox message (e.g., via SMTP/Resend).
type MessageDeliverer func(ctx context.Context, msg *CloudSupportMessageRecord) error

// OutboxWorker polls support_messages for undelivered rows and retries with exponential backoff.
type OutboxWorker struct {
	repo        Repository
	deliver     MessageDeliverer
	interval    time.Duration
	leaseTTL    time.Duration
	maxAttempts int32
	batchSize   int32
	now         func() time.Time
}

func NewOutboxWorker(repo Repository, deliver MessageDeliverer) *OutboxWorker {
	return &OutboxWorker{
		repo:        repo,
		deliver:     deliver,
		interval:    15 * time.Second,
		leaseTTL:    60 * time.Second,
		maxAttempts: 6,
		batchSize:   20,
		now:         func() time.Time { return time.Now().UTC() },
	}
}

func (w *OutboxWorker) Start(ctx context.Context) {
	if w == nil || w.repo == nil || w.deliver == nil {
		return
	}
	go func() {
		ticker := time.NewTicker(w.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := w.RunOnce(ctx); err != nil {
					slog.Warn("support outbox pass failed", "error", err)
				}
			}
		}
	}()
}

// RunOnce claims due messages using SKIP LOCKED leases and attempts delivery once per row.
func (w *OutboxWorker) RunOnce(ctx context.Context) error {
	if w == nil || w.repo == nil || w.deliver == nil {
		return nil
	}
	now := w.now()
	leaseID := newLeaseID()
	msgs, err := w.repo.ClaimPendingMessages(ctx, w.maxAttempts, now, now.Add(w.leaseTTL), w.batchSize, leaseID)
	if err != nil {
		return err
	}
	for _, msg := range msgs {
		if err := w.deliver(ctx, msg); err != nil {
			backoff := retryBackoff(msg.Attempts)
			if markErr := w.repo.MarkMessageFailed(ctx, msg.ID, leaseID, err.Error(), now.Add(backoff)); markErr != nil {
				slog.Warn("failed marking support outbox message failed", "id", msg.ID, "error", markErr)
			}
			continue
		}
		if markErr := w.repo.MarkMessageDelivered(ctx, msg.ID, leaseID, w.now()); markErr != nil {
			slog.Warn("failed marking support outbox message delivered", "id", msg.ID, "error", markErr)
		}
	}
	return nil
}

func retryBackoff(attempts int) time.Duration {
	if attempts <= 1 {
		return 30 * time.Second
	}
	d := 30 * time.Second
	for i := 1; i < attempts && d < 30*time.Minute; i++ {
		d *= 2
	}
	if d > 30*time.Minute {
		return 30 * time.Minute
	}
	return d
}

func newLeaseID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "lease-" + hex.EncodeToString(b)
}

func blockKey(kind, value string) string {
	return strings.ToLower(strings.TrimSpace(kind)) + ":" + strings.ToLower(strings.TrimSpace(value))
}

func blockLookupKeys(email, ip string) []string {
	keys := make([]string, 0, 2)
	if strings.TrimSpace(email) != "" {
		keys = append(keys, blockKey("email", email))
	}
	if strings.TrimSpace(ip) != "" {
		keys = append(keys, blockKey("ip", ip))
	}
	return keys
}

func matchesSearch(subject, message, query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(subject), q) || strings.Contains(strings.ToLower(message), q)
}
