CREATE TABLE IF NOT EXISTS raw_events (
    id          BIGSERIAL PRIMARY KEY,
    event_name  TEXT        NOT NULL,
    user_id     TEXT,
    occurred_at TIMESTAMPTZ NOT NULL,
    day         DATE        NOT NULL,
    properties  JSONB
);

CREATE INDEX IF NOT EXISTS idx_raw_events_day ON raw_events(day);
CREATE INDEX IF NOT EXISTS idx_raw_events_user_day ON raw_events(user_id, day);
CREATE INDEX IF NOT EXISTS idx_raw_events_event_day ON raw_events(event_name, day);
