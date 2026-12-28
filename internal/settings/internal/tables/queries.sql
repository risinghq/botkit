-- name: All :many
SELECT * FROM site_settings;

-- name: Save :exec
INSERT OR REPLACE INTO site_settings (key, value, is_sealed) VALUES (@key, @value, @is_sealed);

-- name: Remove :exec
DELETE FROM site_settings WHERE key = @key;
