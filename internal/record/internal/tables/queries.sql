-- name: Add :exec
INSERT INTO record_entries (at, version, level, name, message, attrs) VALUES (?, ?, ?, ?, ?, ?);

-- name: Since :many
SELECT * FROM record_entries WHERE at >= ? ORDER BY at, id;

-- name: Before :many
-- The last events before a time, newest first.
SELECT name FROM record_entries
WHERE at < ? AND level = 'EVENT' AND name IN ('started', 'stopped', 'connected', 'disconnected', 'session_ended')
ORDER BY at DESC, id DESC
LIMIT 1;

-- name: First :one
SELECT CAST(COALESCE(MIN(at), 0) AS INTEGER) FROM record_entries;

-- name: DropBefore :exec
DELETE FROM record_entries WHERE at < ?;
