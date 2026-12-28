CREATE TABLE IF NOT EXISTS site_settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    -- Set for a secret, whose value the vault sealed.
    is_sealed INTEGER NOT NULL
);
