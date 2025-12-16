// ABOUTME: Tests for health monitoring endpoint.
// ABOUTME: Verifies stream health reporting works correctly.

package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthHandler(t *testing.T) {
	h := NewHealthMonitor()
	h.UpdateStream("front-door", StatusRunning, 10, 10, 0)
	h.UpdateStream("garage", StatusReconnecting, 5, 4, 1)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp HealthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if len(resp.Streams) != 2 {
		t.Errorf("expected 2 streams, got %d", len(resp.Streams))
	}
}

func TestHealthMonitor_UpdateStream(t *testing.T) {
	h := NewHealthMonitor()

	h.UpdateStream("test", StatusRunning, 5, 5, 0)

	status := h.GetStream("test")
	if status == nil {
		t.Fatal("expected stream status")
	}
	if status.Status != StatusRunning {
		t.Errorf("expected running, got %s", status.Status)
	}
	if status.ChunksTotal != 5 {
		t.Errorf("expected 5 chunks, got %d", status.ChunksTotal)
	}
}

func TestHealthResponse_JSON(t *testing.T) {
	h := NewHealthMonitor()
	h.UpdateStream("test", StatusRunning, 1, 1, 0)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected application/json, got %s", contentType)
	}
}

func init() {
	// Ensure time package is used
	_ = time.Now()
}
