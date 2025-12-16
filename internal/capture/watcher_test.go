// ABOUTME: Tests for chunk file watcher.
// ABOUTME: Detects completed WAV chunks and sends them to channel.

package capture

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatcher_DetectsNewChunks(t *testing.T) {
	dir := t.TempDir()
	chunks := make(chan string, 10)

	w := &Watcher{
		Dir:          dir,
		Pattern:      "*.wav",
		Chunks:       chunks,
		PollRate:     100 * time.Millisecond,
		ChunkSeconds: 0, // No age check for tests - defaults to 30s if 0
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go w.Watch(ctx)

	// Give watcher time to start
	time.Sleep(50 * time.Millisecond)

	// Create a chunk file with old modification time (so it passes age check)
	chunkPath := filepath.Join(dir, "test-2024-12-16-10-00-00.wav")
	if err := os.WriteFile(chunkPath, []byte("fake wav data"), 0644); err != nil {
		t.Fatalf("failed to create chunk: %v", err)
	}
	// Backdate the file to make it "old enough"
	oldTime := time.Now().Add(-1 * time.Minute)
	os.Chtimes(chunkPath, oldTime, oldTime)

	// Wait for chunk to be detected
	select {
	case path := <-chunks:
		if path != chunkPath {
			t.Errorf("expected %s, got %s", chunkPath, path)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("timeout waiting for chunk detection")
	}
}

func TestWatcher_IgnoresDuplicates(t *testing.T) {
	dir := t.TempDir()
	chunks := make(chan string, 10)

	// Pre-create a file
	existingPath := filepath.Join(dir, "existing.wav")
	if err := os.WriteFile(existingPath, []byte("data"), 0644); err != nil {
		t.Fatalf("failed to create file: %v", err)
	}

	w := &Watcher{
		Dir:      dir,
		Pattern:  "*.wav",
		Chunks:   chunks,
		PollRate: 50 * time.Millisecond,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go w.Watch(ctx)

	// Wait a bit - existing file should not be sent
	time.Sleep(200 * time.Millisecond)

	select {
	case path := <-chunks:
		t.Errorf("should not have received existing file: %s", path)
	default:
		// Good - no duplicate
	}
}
