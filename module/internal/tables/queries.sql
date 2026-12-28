-- name: CommunityOf :one
SELECT community FROM module_places WHERE chat = @chat;

-- name: Chats :many
SELECT chat FROM module_places;

-- name: SetCommunity :exec
INSERT INTO module_places (chat, community) VALUES (@chat, @community)
ON CONFLICT (chat) DO UPDATE SET community = excluded.community;

-- name: AddPlace :exec
INSERT OR IGNORE INTO module_places (chat, community) VALUES (@chat, @community);

-- name: RemovePlace :exec
DELETE FROM module_places WHERE chat = @chat;

-- name: Setting :one
SELECT value FROM module_settings WHERE community = @community AND module = @module AND key = @key;

-- name: SetSetting :exec
INSERT INTO module_settings (community, module, key, value) VALUES (@community, @module, @key, @value)
ON CONFLICT (community, module, key) DO UPDATE SET value = excluded.value;

-- name: RemoveSettingsThatName :exec
DELETE FROM module_settings WHERE value = CAST(@place AS TEXT);

-- The target keeps what it has set itself. A setting that names a chat goes along only
-- when that chat is the one that moves, or is unknown.
-- name: CopySettings :exec
INSERT OR IGNORE INTO module_settings (community, module, key, value)
SELECT CAST(@target AS TEXT), kept.module, kept.key, kept.value FROM module_settings AS kept
WHERE kept.community = @source AND (@source = CAST(@chat AS TEXT) OR kept.value = CAST(@chat AS TEXT)
    OR kept.value NOT IN (SELECT place.chat FROM module_places AS place));

-- name: RemoveMovedSettings :exec
DELETE FROM module_settings
WHERE community = @source AND (@source = CAST(@chat AS TEXT) OR value = CAST(@chat AS TEXT));

-- name: SwitchedOff :many
SELECT module FROM module_switches;

-- name: SwitchOff :exec
INSERT OR IGNORE INTO module_switches (module) VALUES (@module);

-- name: SwitchOn :exec
DELETE FROM module_switches WHERE module = @module;

-- name: CountAnswer :exec
INSERT INTO module_answers (chat, hour, answers, last) VALUES (@chat, @hour, 1, @last)
ON CONFLICT (hour, chat) DO UPDATE SET answers = answers + 1, last = MAX(last, excluded.last);

-- name: AnswersSince :many
SELECT * FROM module_answers WHERE hour >= @hour ORDER BY hour;

-- name: RemoveAnswersBefore :exec
DELETE FROM module_answers WHERE hour < @hour;

-- name: RemoveAnswersIn :exec
DELETE FROM module_answers WHERE chat = @chat;

-- name: People :many
SELECT * FROM module_people ORDER BY name COLLATE NOCASE, address;

-- name: NameOf :one
SELECT name FROM module_people WHERE address = @address;

-- name: SetName :exec
INSERT OR REPLACE INTO module_people (address, name) VALUES (@address, @name);
