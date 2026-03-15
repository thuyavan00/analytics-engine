package http

import (
	"encoding/json"
	"net/http"
	"time"
)

type HealthResponse struct {
	Status string    `json:"status"`
	Time   time.Time `json:"time"`
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	resp := HealthResponse{
		Status: "ok",
		Time:   time.Now().UTC(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

type VersionResponse struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func VersionHandler(w http.ResponseWriter, r *http.Request) {
	resp := VersionResponse{
		Name:    "analytics-engine",
		Version: "0.1.0",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
