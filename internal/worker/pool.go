package worker

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	appdb "github.com/thuyavan00/analytics-engine/internal/db"
	"github.com/thuyavan00/analytics-engine/internal/event"
)

type Pool struct {
	ch      chan event.Event
	dbPool  *pgxpool.Pool
	wg      sync.WaitGroup
	batch   int
	workers int
}

func NewPool(dbPool *pgxpool.Pool, workerCount, batchSize, chanSize int) *Pool {
	return &Pool{
		ch:      make(chan event.Event, chanSize),
		dbPool:  dbPool,
		batch:   batchSize,
		workers: workerCount,
	}
}

func (p *Pool) Start() {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.workerLoop()
	}
}

// Submit enqueues an event non-blocking; logs and drops if channel is full.
func (p *Pool) Submit(e event.Event) {
	select {
	case p.ch <- e:
	default:
		log.Printf("worker pool channel full, dropping event: %s", e.EventName)
	}
}

// Stop closes the event channel and waits for all workers to flush and exit.
func (p *Pool) Stop() {
	close(p.ch)
	p.wg.Wait()
}

func (p *Pool) workerLoop() {
	defer p.wg.Done()
	buf := make([]event.Event, 0, p.batch)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	flush := func() {
		if len(buf) == 0 {
			return
		}
		if err := appdb.InsertRawEvents(context.Background(), p.dbPool, buf); err != nil {
			log.Printf("worker: insert error: %v", err)
		}
		buf = buf[:0]
	}

	for {
		select {
		case e, ok := <-p.ch:
			if !ok {
				flush()
				return
			}
			buf = append(buf, e)
			if len(buf) >= p.batch {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}
