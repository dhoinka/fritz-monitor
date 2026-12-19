CREATE TABLE IF NOT EXISTS readings (
    id INTEGER PRIMARY KEY,
    create_at INTEGER NOT NULL,
    model TEXT NOT NULL,
    firmware TEXT NOT NULL,
    wan_status TEXT NOT NULL,
    ip TEXT NOT NULL,
    uptime INTEGER,
    wan_seconds INTEGER,
    received INTEGER,
    sent INTEGER,
    hosts INTEGER,
    download REAL,
    upload REAL,
    warnings TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS readings_time ON readings(create_at, id);
