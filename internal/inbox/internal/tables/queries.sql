-- name: Keep :one
INSERT INTO inbox_messages (chat, at, message) VALUES (?, ?, ?) RETURNING id;

-- name: Kept :many
SELECT * FROM inbox_messages ORDER BY id;

-- name: MarkRetried :exec
UPDATE inbox_messages SET retried = 1 WHERE id = ?;

-- name: Drop :exec
DELETE FROM inbox_messages WHERE id = ?;

-- name: DropChat :exec
DELETE FROM inbox_messages WHERE chat = ?;
