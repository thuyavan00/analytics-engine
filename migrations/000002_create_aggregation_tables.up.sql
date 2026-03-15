CREATE TABLE IF NOT EXISTS daily_event_counts (
    event_name  TEXT    NOT NULL,
    date        DATE    NOT NULL,
    count       BIGINT  NOT NULL DEFAULT 0,
    PRIMARY KEY (event_name, date)
);

CREATE TABLE IF NOT EXISTS daily_active_users (
    date  DATE    NOT NULL PRIMARY KEY,
    dau   BIGINT  NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS events_per_path (
    path   TEXT    NOT NULL,
    date   DATE    NOT NULL,
    count  BIGINT  NOT NULL DEFAULT 0,
    PRIMARY KEY (path, date)
);
