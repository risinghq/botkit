-- name: Chosen :many
SELECT chat FROM chosen_chats;

-- name: Choose :exec
INSERT OR IGNORE INTO chosen_chats (chat) VALUES (?);

-- name: Drop :exec
DELETE FROM chosen_chats WHERE chat = ?;
