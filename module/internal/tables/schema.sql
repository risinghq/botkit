-- The community that each chat was in when the bot last saw it.
CREATE TABLE IF NOT EXISTS module_places (
    chat TEXT PRIMARY KEY,
    community TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS module_settings (
    community TEXT NOT NULL,
    module TEXT NOT NULL,
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    PRIMARY KEY (community, module, key)
);

-- A row is a module that the operator switched off.
CREATE TABLE IF NOT EXISTS module_switches (
    module TEXT PRIMARY KEY
);

-- How many messages the bot answered in a chat within an hour. hour counts them from
-- 1970, and last is when the newest message came, in Unix seconds.
CREATE TABLE IF NOT EXISTS module_answers (
    chat TEXT NOT NULL,
    hour INTEGER NOT NULL,
    answers INTEGER NOT NULL,
    last INTEGER NOT NULL,
    PRIMARY KEY (hour, chat)
);

CREATE TABLE IF NOT EXISTS module_people (
    address TEXT PRIMARY KEY,
    name TEXT NOT NULL
);
