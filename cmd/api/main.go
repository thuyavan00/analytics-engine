package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/thuyavan00/analytics-engine/internal/config"
	apphttp "github.com/thuyavan00/analytics-engine/internal/http"
)

func main() {
	cfg := config.Load()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", apphttp.HealthHandler)
	mux.HandleFunc("/version", apphttp.VersionHandler)

	loggedHandler := apphttp.LoggingMiddleware(mux)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("starting analytics-engine on %s\n", addr)

	if err := http.ListenAndServe(addr, loggedHandler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
