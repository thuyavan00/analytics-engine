package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/thuyavan00/analytics-engine/internal/event"
)

// InsertRawEvents bulk-inserts events using PostgreSQL COPY protocol.
func InsertRawEvents(ctx context.Context, pool *pgxpool.Pool, events []event.Event) error {
	_, err := pool.CopyFrom(
		ctx,
		pgx.Identifier{"raw_events"},
		[]string{"event_name", "user_id", "occurred_at", "day", "properties"},
		pgx.CopyFromSlice(len(events), func(i int) ([]any, error) {
			e := events[i]
			return []any{e.EventName, e.UserID, e.OccurredAt, e.Day, e.Properties}, nil
		}),
	)
	return err
}

// UpsertDailyEventCounts aggregates raw_events for the given date into daily_event_counts.
func UpsertDailyEventCounts(ctx context.Context, pool *pgxpool.Pool, date time.Time) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO daily_event_counts (event_name, date, count)
		SELECT event_name, day, COUNT(*)
		FROM raw_events
		WHERE day = $1
		GROUP BY event_name, day
		ON CONFLICT (event_name, date) DO UPDATE SET count = EXCLUDED.count
	`, date)
	return err
}

// UpsertDailyActiveUsers aggregates distinct user_ids for the given date into daily_active_users.
func UpsertDailyActiveUsers(ctx context.Context, pool *pgxpool.Pool, date time.Time) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO daily_active_users (date, dau)
		SELECT day, COUNT(DISTINCT user_id)
		FROM raw_events
		WHERE day = $1
		  AND user_id IS NOT NULL
		  AND user_id <> ''
		GROUP BY day
		ON CONFLICT (date) DO UPDATE SET dau = EXCLUDED.dau
	`, date)
	return err
}

// UpsertEventsPerPath aggregates path counts from properties for the given date.
func UpsertEventsPerPath(ctx context.Context, pool *pgxpool.Pool, date time.Time) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO events_per_path (path, date, count)
		SELECT properties->>'path', day, COUNT(*)
		FROM raw_events
		WHERE day = $1
		  AND properties->>'path' IS NOT NULL
		GROUP BY properties->>'path', day
		ON CONFLICT (path, date) DO UPDATE SET count = EXCLUDED.count
	`, date)
	return err
}

// DAURow holds a single day's active user count.
type DAURow struct {
	Date time.Time `json:"date"`
	DAU  int64     `json:"dau"`
}

// QueryDAU returns daily active users between from and to (inclusive).
func QueryDAU(ctx context.Context, pool *pgxpool.Pool, from, to time.Time) ([]DAURow, error) {
	rows, err := pool.Query(ctx, `
		SELECT date, dau FROM daily_active_users
		WHERE date >= $1 AND date <= $2
		ORDER BY date
	`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []DAURow
	for rows.Next() {
		var r DAURow
		if err := rows.Scan(&r.Date, &r.DAU); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

// EventCountRow holds an event count for a given name and date.
type EventCountRow struct {
	Date      time.Time `json:"date"`
	EventName string    `json:"event_name"`
	Count     int64     `json:"count"`
}

// QueryEventCounts returns daily counts for a specific event name between from and to.
func QueryEventCounts(ctx context.Context, pool *pgxpool.Pool, name string, from, to time.Time) ([]EventCountRow, error) {
	rows, err := pool.Query(ctx, `
		SELECT date, event_name, count FROM daily_event_counts
		WHERE event_name = $1 AND date >= $2 AND date <= $3
		ORDER BY date
	`, name, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []EventCountRow
	for rows.Next() {
		var r EventCountRow
		if err := rows.Scan(&r.Date, &r.EventName, &r.Count); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

// PathRow holds a path and its total event count over a date range.
type PathRow struct {
	Path  string `json:"path"`
	Count int64  `json:"count"`
}

// QueryTopPaths returns the top N paths by event count between from and to.
func QueryTopPaths(ctx context.Context, pool *pgxpool.Pool, from, to time.Time, limit int) ([]PathRow, error) {
	rows, err := pool.Query(ctx, `
		SELECT path, SUM(count) AS count FROM events_per_path
		WHERE date >= $1 AND date <= $2
		GROUP BY path
		ORDER BY count DESC
		LIMIT $3
	`, from, to, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []PathRow
	for rows.Next() {
		var r PathRow
		if err := rows.Scan(&r.Path, &r.Count); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}
