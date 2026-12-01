-- name: CreateCheck :one
INSERT INTO af_checks (id, from_account_id, to_account_id, amount, currency, verdict, triggered_rules, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, now())
RETURNING *;

-- name: UpsertDailyAggregate :exec
INSERT INTO daily_aggregates (account_id, day, total_amount)
VALUES ($1, $2, $3)
ON CONFLICT (account_id, day)
DO UPDATE SET total_amount = daily_aggregates.total_amount + EXCLUDED.total_amount;

-- name: GetDailyTotal :one
SELECT COALESCE(total_amount, 0)::BIGINT AS total FROM daily_aggregates
WHERE account_id = $1 AND day = $2;