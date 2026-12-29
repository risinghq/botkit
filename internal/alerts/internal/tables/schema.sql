-- The one row says where the alerts go and what the operator knows already. There is
-- none while the alerts are off. Times are Unix milliseconds, and 0 is never.
CREATE TABLE IF NOT EXISTS alerts (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    topic TEXT NOT NULL,
    -- told_until is the end of the time whose trouble the operator knows.
    told_until INTEGER NOT NULL,
    -- trouble_at is when the last alert about trouble went out.
    trouble_at INTEGER NOT NULL DEFAULT 0,
    -- offline_told is 1 from the alert that the bot has no connection until it has one.
    offline_told INTEGER NOT NULL DEFAULT 0,
    -- beat_at is when the bot last put off the alert that it is down.
    beat_at INTEGER NOT NULL DEFAULT 0,
    -- email is the address that gets the alerts, or '' when they go to the ntfy app.
    email TEXT NOT NULL DEFAULT ''
);
