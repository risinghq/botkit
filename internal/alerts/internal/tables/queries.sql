-- name: Get :one
SELECT * FROM alerts;

-- name: Start :exec
INSERT OR REPLACE INTO alerts (id, topic, email, told_until) VALUES (1, ?, ?, ?);

-- name: Save :exec
UPDATE alerts SET told_until = ?, trouble_at = ?, offline_told = ?, beat_at = ?;

-- name: Stop :exec
DELETE FROM alerts;
