-- The table is named after package module, which made it first.
CREATE TABLE IF NOT EXISTS module_vault (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    salt BLOB NOT NULL
);
