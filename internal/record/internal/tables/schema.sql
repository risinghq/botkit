-- A row is an event of the runtime or a line of the bot's log. It never holds what
-- people wrote, who wrote it or in which chat.
CREATE TABLE IF NOT EXISTS record_entries (
    id INTEGER PRIMARY KEY,
    -- Unix milliseconds.
    at INTEGER NOT NULL,
    -- The build of the bot that wrote the row.
    version TEXT NOT NULL,
    -- EVENT for an event of the runtime, or else the level of the line.
    level TEXT NOT NULL,
    name TEXT NOT NULL,
    -- The ID of the message that the bot was dealing with, or empty.
    message TEXT NOT NULL,
    -- The other attributes, as a JSON object.
    attrs TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS record_entries_at ON record_entries (at);
