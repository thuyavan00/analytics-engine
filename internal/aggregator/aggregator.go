package aggregator

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/thuyavan00/analytics-engine/internal/db"
)

type Aggregator struct {
	pool     *pgxpool.Pool
	interval time.Duration
	stop     chan struct{}
	done     chan struct{}
}

func New(pool *pgxpool.Pool, interval time.Duration) *Aggregator {
	return &Aggregator{
		pool:     pool,
		interval: interval,
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
}

func (a *Aggregator) Start() {
	go a.run()
}

func (a *Aggregator) Stop() {
	close(a.stop)
	<-a.done
}

func (a *Aggregator) run() {
	defer close(a.done)
	ticker := time.NewTicker(a.interval)
	defer ticker.Stop()
	for {
		select {
		case t := <-ticker.C:
			a.runOnce(t)
		case <-a.stop:
			return
		}
	}
}

func (a *Aggregator) runOnce(t time.Time) {
	// Aggregate the previous complete day to ensure all events have arrived.
	date := t.UTC().AddDate(0, 0, -1).Truncate(24 * time.Hour)
	ctx := context.Background()

	log.Printf("aggregator: running for %s", date.Format("2006-01-02"))

	if err := db.UpsertDailyEventCounts(ctx, a.pool, date); err != nil {
		log.Printf("aggregator: UpsertDailyEventCounts error: %v", err)
	}
	if err := db.UpsertDailyActiveUsers(ctx, a.pool, date); err != nil {
		log.Printf("aggregator: UpsertDailyActiveUsers error: %v", err)
	}
	if err := db.UpsertEventsPerPath(ctx, a.pool, date); err != nil {
		log.Printf("aggregator: UpsertEventsPerPath error: %v", err)
	}
}
