CREATE TABLE IF NOT EXISTS raw_events (
    id          BIGSERIAL PRIMARY KEY,
    event_name  TEXT        NOT NULL,
    user_id     TEXT,
    occurred_at TIMESTAMPTZ NOT NULL,
    day         DATE        NOT NULL,
    properties  JSONB
);

-- Optional: index to speed up analytics queries
CREATE INDEX IF NOT EXISTS idx_raw_events_day ON raw_events(day);
CREATE INDEX IF NOT EXISTS idx_raw_events_user_day ON raw_events(user_id, day);
CREATE INDEX IF NOT EXISTS idx_raw_events_event_day ON raw_events(event_name, day);

-- Aggregation table: count of each event per day
CREATE TABLE IF NOT EXISTS daily_event_counts (
    event_name  TEXT    NOT NULL,
    date        DATE    NOT NULL,
    count       BIGINT  NOT NULL DEFAULT 0,
    PRIMARY KEY (event_name, date)
);

-- Aggregation table: distinct active users per day
CREATE TABLE IF NOT EXISTS daily_active_users (
    date  DATE    NOT NULL PRIMARY KEY,
    dau   BIGINT  NOT NULL DEFAULT 0
);

-- Aggregation table: event counts per path per day (from properties->>'path')
CREATE TABLE IF NOT EXISTS events_per_path (
    path   TEXT    NOT NULL,
    date   DATE    NOT NULL,
    count  BIGINT  NOT NULL DEFAULT 0,
    PRIMARY KEY (path, date)
);