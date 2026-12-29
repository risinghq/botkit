-- name: AddWording :one
INSERT INTO azumi_wordings (text, note, at) VALUES (?, ?, ?) RETURNING id;

-- name: Wordings :many
SELECT * FROM azumi_wordings ORDER BY id DESC;

-- name: WordingWith :one
SELECT * FROM azumi_wordings WHERE id = ?;

-- name: RemoveWording :exec
DELETE FROM azumi_wordings WHERE id = ?;

-- name: WordingsUsed :many
SELECT wording FROM azumi_wordings_used ORDER BY wording;

-- name: UseWording :exec
INSERT INTO azumi_wordings_used (wording) VALUES (?);

-- name: UseNoWording :exec
DELETE FROM azumi_wordings_used;
