-- name: ListEnabledRules :many
SELECT * FROM rules WHERE enabled = true ORDER BY name;

-- name: ListRules :many
SELECT * FROM rules ORDER BY name LIMIT $1 OFFSET $2;

-- name: CountRules :one
SELECT COUNT(*) FROM rules;

-- name: GetRuleByID :one
SELECT * FROM rules WHERE id = $1;

-- name: GetRuleByName :one
SELECT * FROM rules WHERE name = $1;

-- name: UpdateRule :one
UPDATE rules
SET enabled = $2, params = $3, updated_at = now()
WHERE id = $1
RETURNING *;