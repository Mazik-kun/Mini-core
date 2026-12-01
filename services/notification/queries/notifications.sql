-- name: CreateNotification :one
INSERT INTO notifications (id, event_id, event_type, recipient_user_id, payload, status, available_at)
VALUES ($1, $2, $3, $4, $5, $6, now())
ON CONFLICT (event_id) DO NOTHING
RETURNING *;

-- name: ClaimPending :many
WITH to_claim AS (
    SELECT id FROM notifications
    WHERE status = 'PENDING' AND available_at <= now()
    ORDER BY available_at
    LIMIT $1
    FOR UPDATE SKIP LOCKED
)
UPDATE notifications n
SET attempts = n.attempts + 1
FROM to_claim c
WHERE n.id = c.id
RETURNING n.*;

-- name: MarkSent :exec
UPDATE notifications
SET status = 'SENT', sent_at = now(), last_error = NULL
WHERE id = $1;

-- name: MarkFailed :exec
UPDATE notifications SET status = 'FAILED', last_error = $2 WHERE id = $1;

-- name: Reschedule :exec
UPDATE notifications SET last_error = $2, available_at = $3 WHERE id = $1;

-- name: ListNotifications :many
SELECT * FROM notifications
WHERE ($1::text = '' OR event_type = $1::text)
  AND ($2::text = '' OR status = $2::text)
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;