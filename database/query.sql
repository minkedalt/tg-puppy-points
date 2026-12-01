-- name: GetUserTotal :one
SELECT SUM(value) FROM assignment
WHERE target_tg_id = ?;
