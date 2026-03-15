package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port        string
	DBURL       string
	WorkerCount int
	BatchSize   int
	AggInterval time.Duration
}

func Load() Config {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
		log.Println("APP_PORT not set, defaulting to 8080")
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL is required")
	}

	workerCount := parseInt(os.Getenv("WORKER_COUNT"), 4)
	batchSize := parseInt(os.Getenv("BATCH_SIZE"), 100)
	aggInterval := parseDuration(os.Getenv("AGG_INTERVAL"), time.Minute)

	return Config{
		Port:        port,
		DBURL:       dbURL,
		WorkerCount: workerCount,
		BatchSize:   batchSize,
		AggInterval: aggInterval,
	}
}

func parseInt(s string, def int) int {
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

func parseDuration(s string, def time.Duration) time.Duration {
	if s == "" {
		return def
	}
	v, err := time.ParseDuration(s)
	if err != nil {
		return def
	}
	return v
}
