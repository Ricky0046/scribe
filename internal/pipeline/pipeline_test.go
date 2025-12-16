// ABOUTME: Tests for pipeline orchestration.
// ABOUTME: Verifies capture→transcribe→output flow works correctly.

package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/2389/scribe/internal/config"
)

func TestPipeline_ProcessChunk(t *testing.T) {
	// Create a test chunk file
	dir := t.TempDir()
	chunkPath := filepath.Join(dir, "test-2024-12-16-10-00-00.wav")

	// Create a minimal WAV file (just for parsing test)
	if err := os.WriteFile(chunkPath, []byte("RIFF"), 0644); err != nil {
		t.Fatalf("failed to create chunk: %v", err)
	}

	// Create pipeline without actual whisper model
	p := &Pipeline{
		Stream: config.Stream{
			Name: "test",
			URL:  "rtsp://localhost/test",
		},
		ChunkDir: dir,
	}

	// Test chunk filename parsing through pipeline
	name, ts := p.parseChunkPath(chunkPath)
	if name != "test" {
		t.Errorf("expected name 'test', got %q", name)
	}
	if ts.IsZero() {
		t.Error("expected valid timestamp")
	}
}

func TestPipeline_ContextCancellation(t *testing.T) {
	p := &Pipeline{
		Stream: config.Stream{
			Name: "test",
			URL:  "rtsp://localhost/test",
		},
		ChunkDir: t.TempDir(),
	}

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		p.Run(ctx)
		close(done)
	}()

	// Cancel should stop the pipeline
	cancel()

	select {
	case <-done:
		// Good - pipeline stopped
	case <-time.After(time.Second):
		t.Fatal("pipeline did not stop on context cancellation")
	}
}
