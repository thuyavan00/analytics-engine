package http

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/thuyavan00/analytics-engine/internal/event"
	"github.com/thuyavan00/analytics-engine/internal/worker"
)

type IngestHandler struct {
	pool *worker.Pool
}

func NewIngestHandler(pool *worker.Pool) *IngestHandler {
	return &IngestHandler{pool: pool}
}

type ingestRequest struct {
	EventName  string         `json:"event_name"`
	UserID     string         `json:"user_id"`
	Timestamp  time.Time      `json:"timestamp"`
	Properties map[string]any `json:"properties"`
}

func (h *IngestHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req ingestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	if req.EventName == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "event_name required"})
		return
	}

	if req.Timestamp.IsZero() {
		req.Timestamp = time.Now().UTC()
	}

	day := req.Timestamp.UTC().Truncate(24 * time.Hour)

	h.pool.Submit(event.Event{
		EventName:  req.EventName,
		UserID:     req.UserID,
		OccurredAt: req.Timestamp.UTC(),
		Day:        day,
		Properties: req.Properties,
	})

	writeJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
