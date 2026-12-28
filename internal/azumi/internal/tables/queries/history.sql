-- name: LastExchanges :many
SELECT * FROM azumi_exchanges WHERE chat = @chat ORDER BY id DESC LIMIT @most;

-- name: AddExchange :exec
INSERT INTO azumi_exchanges (chat, asker, question, used, answer, at) VALUES (?, ?, ?, ?, ?, ?);

-- CutExchanges drops all but the last kept of a chat that has more than most.
-- name: CutExchanges :exec
DELETE FROM azumi_exchanges WHERE azumi_exchanges.chat = @chat AND azumi_exchanges.id NOT IN (
    SELECT id FROM azumi_exchanges WHERE chat = @chat ORDER BY id DESC LIMIT @kept
) AND (SELECT count(*) FROM azumi_exchanges WHERE chat = @chat) > CAST(@most AS INTEGER);

-- name: RemoveExchangesOf :exec
DELETE FROM azumi_exchanges WHERE chat = ?;
