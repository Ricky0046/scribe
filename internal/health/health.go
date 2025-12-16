// ABOUTME: Health monitoring for scribe streams.
// ABOUTME: Exposes HTTP endpoint with stream status and metrics.

package health

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

const (
	StatusRunning      = "running"
	StatusReconnecting = "reconnecting"
	StatusError        = "error"
	StatusStopped      = "stopped"
)

type StreamHealth struct {
	Name             string    `json:"name"`
	Status           string    `json:"status"`
	LastChunk        time.Time `json:"last_chunk,omitempty"`
	ChunksTotal      int64     `json:"chunks_total"`
	TranscriptsTotal int64     `json:"transcripts_total"`
	Errors           int64     `json:"errors"`
}

type HealthResponse struct {
	Status  string                  `json:"status"`
	Streams map[string]StreamHealth `json:"streams"`
}

type HealthMonitor struct {
	mu      sync.RWMutex
	streams map[string]*StreamHealth
}

func NewHealthMonitor() *HealthMonitor {
	return &HealthMonitor{
		streams: make(map[string]*StreamHealth),
	}
}

func (h *HealthMonitor) UpdateStream(name, status string, chunks, transcripts, errors int64) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.streams[name] = &StreamHealth{
		Name:             name,
		Status:           status,
		LastChunk:        time.Now(),
		ChunksTotal:      chunks,
		TranscriptsTotal: transcripts,
		Errors:           errors,
	}
}

func (h *HealthMonitor) GetStream(name string) *StreamHealth {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.streams[name]
}

func (h *HealthMonitor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	// Determine overall status
	overallStatus := "healthy"
	for _, s := range h.streams {
		if s.Status == StatusError {
			overallStatus = "degraded"
			break
		}
	}

	resp := HealthResponse{
		Status:  overallStatus,
		Streams: make(map[string]StreamHealth),
	}

	for name, s := range h.streams {
		resp.Streams[name] = *s
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
