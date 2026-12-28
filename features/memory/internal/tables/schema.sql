-- The chat is empty for what holds in every chat. The author is a name to show, and
-- the owner the address of that person, empty when the operator wrote it or nobody
-- knows. A personal memory is read only when its owner writes.
CREATE TABLE IF NOT EXISTS memories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    chat TEXT NOT NULL,
    text TEXT NOT NULL,
    at INTEGER NOT NULL,
    author TEXT NOT NULL DEFAULT '',
    owner TEXT NOT NULL DEFAULT '',
    personal BOOLEAN NOT NULL DEFAULT FALSE
);
