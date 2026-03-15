package event

import "time"

type Event struct {
	EventName  string
	UserID     string
	OccurredAt time.Time
	Day        time.Time      // date-only, derived at ingest
	Properties map[string]any // stored as JSONB
}
