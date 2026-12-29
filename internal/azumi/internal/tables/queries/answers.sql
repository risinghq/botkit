-- name: AddAnswer :exec
INSERT INTO azumi_answers (chat, message, version, model, asker, question, used, answer, failure, took, micros, searches, at, wording)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: AnswersSince :many
SELECT * FROM azumi_answers WHERE at >= @since ORDER BY id;

-- name: DropAnswersBefore :exec
DELETE FROM azumi_answers WHERE at < @before;

-- name: RemoveAnswersOf :exec
DELETE FROM azumi_answers WHERE chat = ?;
