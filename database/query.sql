-- name: GetUserBalance :one
SELECT SUM(value) FROM tax
WHERE target_tg_id = ?;
