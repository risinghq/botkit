-- A row is a message that the bot took and has not dealt with yet. It goes as soon
-- as the bot is done with the message.
CREATE TABLE IF NOT EXISTS inbox_messages (
    id INTEGER PRIMARY KEY,
    chat TEXT NOT NULL,
    -- When the bot took the message, in Unix milliseconds.
    at INTEGER NOT NULL,
    -- 1 once the bot began with the message again after a restart.
    retried INTEGER NOT NULL DEFAULT 0,
    -- The message, as JSON.
    message BLOB NOT NULL
);

CREATE INDEX IF NOT EXISTS inbox_messages_chat ON inbox_messages (chat);
