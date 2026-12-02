-- name: GetUserBalance :one
SELECT
    SUM(value)
FROM
    assignment
WHERE
    target_tg_id = ?
    AND chat_id = ?;

-- name: GetBalances :many
SELECT
    target_tg_id AS tg_id,
    userinfo.tg_first_name AS tg_first_name,
    SUM(value) AS balance
FROM
    assignment
    INNER JOIN userinfo ON assignment.target_tg_id = userinfo.tg_id
WHERE
    assignment.chat_id = ?
GROUP BY
    target_tg_id
ORDER BY
    balance DESC;

-- name: GetAssignment :one
SELECT
    source_msg_id,
    target_msg_id
FROM
    assignment
WHERE
    source_msg_id = ?
    AND target_msg_id = ?;

-- name: CreateAssignment :exec
INSERT INTO assignment (source_tg_id, target_tg_id, source_msg_id, target_msg_id, chat_id, value)
    VALUES (?, ?, ?, ?, ?, ?);

-- name: CreateReplaceUserInfo :exec
INSERT
    OR REPLACE INTO userinfo (tg_id, tg_first_name, tg_last_name, tg_username)
        VALUES (?, ?, ?, ?);

