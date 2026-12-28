-- name: AddSalt :exec
INSERT OR IGNORE INTO module_vault (id, salt) VALUES (1, @salt);

-- name: Salt :one
SELECT salt FROM module_vault;
