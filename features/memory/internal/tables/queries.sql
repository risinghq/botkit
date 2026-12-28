-- name: AllMemories :many
SELECT * FROM memories ORDER BY id DESC;

-- name: MemoriesOf :many
SELECT * FROM memories WHERE chat = ? ORDER BY id;

-- SharedIn lists what every answer in a chat reads, with what holds in every chat.
-- name: SharedIn :many
SELECT * FROM memories WHERE chat IN (@chat, '') AND NOT personal ORDER BY id;

-- name: PersonalOf :many
SELECT * FROM memories WHERE chat = ? AND owner = ? AND personal ORDER BY id;

-- name: CountMemories :one
SELECT count(*) FROM memories;

-- AddMemory adds nothing when the memories of the chat, or those of the owner there,
-- are already the most. Personal ones and the others count apart.
-- name: AddMemory :one
INSERT INTO memories (chat, text, at, author, owner, personal)
SELECT @chat, @text, @at, @author, @owner, @personal
WHERE (SELECT count(*) FROM memories m WHERE m.chat = @chat AND NOT m.personal AND NOT @personal) < CAST(@most AS INTEGER)
    AND (SELECT count(*) FROM memories m WHERE m.chat = @chat AND m.owner = @owner AND m.personal = @personal) < CAST(@share AS INTEGER)
RETURNING id;

-- name: MemoryOf :one
SELECT * FROM memories WHERE chat = ? AND id = ?;

-- name: ChangeMemory :exec
UPDATE memories SET text = ?, at = ? WHERE id = ?;

-- name: RemoveMemory :exec
DELETE FROM memories WHERE id = ?;

-- name: RemoveMemoriesOf :exec
DELETE FROM memories WHERE chat = ?;

-- name: RemoveAllMemories :exec
DELETE FROM memories;

-- name: MoveMemory :execrows
UPDATE memories SET chat = @target WHERE chat = @source AND id = @id;

-- name: CopyMemory :execrows
INSERT INTO memories (chat, text, at, author, owner, personal)
SELECT @target, m.text, m.at, m.author, m.owner, m.personal FROM memories m WHERE m.chat = @source AND m.id = @id;
