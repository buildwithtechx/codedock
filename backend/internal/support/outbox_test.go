package support

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestOutboxWorkerDeliveryAndRetry(t *testing.T) {
	repo := newMemorySupportRepo()
	now := time.Now().UTC()
	msg := &CloudSupportMessageRecord{
		ID:        "msg-1",
		TicketID:  "SUP-1",
		Author:    CloudSupportAuthorCustomer,
		Body:      "help",
		CreatedAt: now,
	}
	if err := repo.AddMessage(context.Background(), msg, now); err != nil {
		t.Fatalf("add message: %v", err)
	}

	failWorker := NewOutboxWorker(repo, func(context.Context, *CloudSupportMessageRecord) error {
		return errors.New("smtp down")
	})
	if err := failWorker.RunOnce(context.Background()); err != nil {
		t.Fatalf("first run: %v", err)
	}
	if msg.Delivered != nil || msg.Attempts != 1 || msg.LastError != "smtp down" || msg.LeaseID != "" {
		t.Fatalf("unexpected state after failure: %+v", msg)
	}

	okWorker := NewOutboxWorker(repo, func(context.Context, *CloudSupportMessageRecord) error {
		return nil
	})
	if err := okWorker.RunOnce(context.Background()); err != nil {
		t.Fatalf("second run: %v", err)
	}
	if msg.Delivered == nil || msg.Attempts != 2 || msg.LastError != "" || msg.LeaseID != "" {
		t.Fatalf("unexpected state after delivery: %+v", msg)
	}
}

func TestSupportBlockCheck(t *testing.T) {
	repo := newMemorySupportRepo()
	_ = repo.UpsertBlock(context.Background(), SupportBlock{
		Key:   blockKey("email", "spam@example.com"),
		Kind:  "email",
		Value: "spam@example.com",
	})
	blocked, err := repo.IsBlocked(context.Background(), "SPAM@example.com", "1.2.3.4")
	if err != nil || !blocked {
		t.Fatalf("expected email to be blocked, got blocked=%v err=%v", blocked, err)
	}
	blocked, err = repo.IsBlocked(context.Background(), "ok@example.com", "1.2.3.4")
	if err != nil || blocked {
		t.Fatalf("expected clean email to pass, got blocked=%v err=%v", blocked, err)
	}
}
