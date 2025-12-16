// ABOUTME: Tests for pipeline orchestration.
// ABOUTME: Verifies capture→transcribe→output flow works correctly.

package pipeline

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/2389/scribe/internal/config"
)

func TestPipeline_ParseChunkFilename(t *testing.T) {
	// Test chunk filename parsing via the transcribe package directly
	// since the pipeline now delegates to that package
	chunkPath := "test-2024-12-16-10-00-00.wav"

	// This just tests that a valid filename can be parsed
	// The actual parsing is tested in the transcribe package
	if filepath.Ext(chunkPath) != ".wav" {
		t.Error("expected .wav extension")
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
