-- name: AllMemories :many
SELECT * FROM azumi_memories ORDER BY id DESC;

-- name: MemoriesOf :many
SELECT * FROM azumi_memories WHERE chat = ? ORDER BY id;

-- MemoriesSeenBy lists those of a chat with those of every chat.
-- name: MemoriesSeenBy :many
SELECT * FROM azumi_memories WHERE chat = ? OR chat = '' ORDER BY id;

-- name: CountMemories :one
SELECT count(*) FROM azumi_memories;

-- AddMemory adds nothing when the chat already has the most.
-- name: AddMemory :one
INSERT INTO azumi_memories (chat, text, author, owner, at)
SELECT @chat, @text, @author, @owner, @at
WHERE (SELECT count(*) FROM azumi_memories m WHERE m.chat = @chat) < CAST(@most AS INTEGER)
RETURNING id;

-- name: MemoryOf :one
SELECT * FROM azumi_memories WHERE chat = ? AND id = ?;

-- name: RemoveMemory :exec
DELETE FROM azumi_memories WHERE id = ?;

-- name: RemoveMemoriesOf :exec
DELETE FROM azumi_memories WHERE chat = ?;

-- name: RemoveAllMemories :exec
DELETE FROM azumi_memories;

-- name: MoveMemory :execrows
UPDATE azumi_memories SET chat = @target WHERE chat = @source AND id = @id;

-- name: CopyMemory :execrows
INSERT INTO azumi_memories (chat, text, author, owner, at)
SELECT @target, m.text, m.author, m.owner, m.at FROM azumi_memories m WHERE m.chat = @source AND m.id = @id;
