-- name: GetUserTotal :one
SELECT
    SUM(value)
FROM
    assignment
WHERE
    target_tg_id = ?;

-- name: GetAssignment :one
SELECT
    source_msg_id,
    target_msg_id
FROM
    assignment
WHERE
    source_msg_id = ?
    AND target_msg_id = ?;

