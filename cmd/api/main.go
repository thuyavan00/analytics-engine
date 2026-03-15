package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/thuyavan00/analytics-engine/internal/aggregator"
	"github.com/thuyavan00/analytics-engine/internal/config"
	appdb "github.com/thuyavan00/analytics-engine/internal/db"
	apphttp "github.com/thuyavan00/analytics-engine/internal/http"
	"github.com/thuyavan00/analytics-engine/internal/worker"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbPool, err := appdb.Connect(ctx, cfg.DBURL)
	if err != nil {
		log.Fatalf("db connect failed: %v", err)
	}
	defer dbPool.Close()

	if err := appdb.RunMigrations(dbPool, "migrations"); err != nil {
		log.Fatalf("migrations failed: %v", err)
	}

	chanSize := cfg.WorkerCount * cfg.BatchSize * 10
	workerPool := worker.NewPool(dbPool, cfg.WorkerCount, cfg.BatchSize, chanSize)
	workerPool.Start()

	agg := aggregator.New(dbPool, cfg.AggInterval)
	agg.Start()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", apphttp.HealthHandler)
	mux.HandleFunc("/version", apphttp.VersionHandler)

	ingest := apphttp.NewIngestHandler(workerPool)
	mux.Handle("/v1/events", ingest)

	metrics := apphttp.NewMetricsHandler(dbPool)
	mux.HandleFunc("/v1/metrics/dau", metrics.DAU)
	mux.HandleFunc("/v1/metrics/events", metrics.Events)
	mux.HandleFunc("/v1/metrics/top-paths", metrics.TopPaths)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      apphttp.LoggingMiddleware(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("starting analytics-engine on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
	agg.Stop()
	workerPool.Stop()

	log.Println("shutdown complete")
}
