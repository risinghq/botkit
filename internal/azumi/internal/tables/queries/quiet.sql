-- name: IsQuiet :one
SELECT EXISTS (SELECT 1 FROM azumi_quiet WHERE person = ?);

-- name: AddQuiet :exec
INSERT OR IGNORE INTO azumi_quiet (person) VALUES (?);

-- name: RemoveQuiet :exec
DELETE FROM azumi_quiet WHERE person = ?;
