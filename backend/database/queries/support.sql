-- name: ListSupportTicketsByAccount :many
SELECT id, account_id, subject, category, status, message, created_at, updated_at
FROM support_tickets
WHERE account_id = $1
ORDER BY created_at DESC, id DESC;

-- name: GetSupportTicket :one
SELECT id, account_id, subject, category, status, message, created_at, updated_at
FROM support_tickets
WHERE id = $1;

-- name: CreateSupportTicket :exec
INSERT INTO support_tickets (id, account_id, subject, category, status, message, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: UpdateSupportTicketStatus :exec
UPDATE support_tickets
SET status = $2, updated_at = $3
WHERE id = $1;

-- name: TouchSupportTicket :exec
UPDATE support_tickets
SET updated_at = $2
WHERE id = $1;

-- name: ListSupportMessagesByTicket :many
SELECT id, ticket_id, author, body, kind, resolve, attempts, next_attempt_at, lease_id, delivered_at, last_error, created_at
FROM support_messages
WHERE ticket_id = $1
ORDER BY created_at ASC, id ASC;

-- name: CreateSupportMessage :exec
INSERT INTO support_messages (id, ticket_id, author, body, kind, resolve, next_attempt_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ClaimPendingSupportMessages :many
WITH candidates AS (
    SELECT sm.id
    FROM support_messages sm
    WHERE sm.delivered_at IS NULL
      AND sm.attempts < $1
      AND (sm.next_attempt_at IS NULL OR sm.next_attempt_at <= $2)
      AND (sm.lease_id IS NULL OR sm.next_attempt_at <= $2)
    ORDER BY sm.next_attempt_at ASC NULLS FIRST, sm.created_at ASC
    LIMIT $3
    FOR UPDATE SKIP LOCKED
)
UPDATE support_messages m
SET lease_id = $4,
    attempts = m.attempts + 1,
    next_attempt_at = $5
FROM candidates c
WHERE m.id = c.id
RETURNING m.id, m.ticket_id, m.author, m.body, m.kind, m.resolve, m.attempts, m.next_attempt_at, m.lease_id, m.delivered_at, m.last_error, m.created_at;

-- name: MarkSupportMessageDelivered :exec
UPDATE support_messages
SET delivered_at = $2, lease_id = NULL, last_error = ''
WHERE id = $1 AND lease_id = $3;

-- name: MarkSupportMessageFailed :exec
UPDATE support_messages
SET lease_id = NULL, last_error = $2, next_attempt_at = $3
WHERE id = $1 AND lease_id = $4;

-- name: GetSupportBlock :one
SELECT key, kind, value, reason, created_at
FROM support_blocks
WHERE key = $1;

-- name: UpsertSupportBlock :exec
INSERT INTO support_blocks (key, kind, value, reason, created_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (key) DO UPDATE
SET reason = EXCLUDED.reason;

-- name: DeleteSupportBlock :execrows
DELETE FROM support_blocks WHERE key = $1;

-- name: ListSupportBlocks :many
SELECT key, kind, value, reason, created_at
FROM support_blocks
ORDER BY created_at DESC;
