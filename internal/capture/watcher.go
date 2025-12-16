// ABOUTME: Watches directory for new WAV chunk files.
// ABOUTME: Sends completed chunk paths to channel for transcription.

package capture

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Watcher struct {
	Dir          string
	Pattern      string
	Chunks       chan<- string
	PollRate     time.Duration
	ChunkSeconds int // Minimum age before processing

	mu   sync.Mutex
	seen map[string]bool
	ctx  context.Context
}

func (w *Watcher) Watch(ctx context.Context) error {
	w.ctx = ctx
	w.seen = make(map[string]bool)

	// Scan existing files to avoid processing old chunks
	existing, err := filepath.Glob(filepath.Join(w.Dir, w.Pattern))
	if err != nil {
		log.Printf("watcher glob error during init: %v", err)
	}
	for _, f := range existing {
		w.seen[f] = true
	}

	ticker := time.NewTicker(w.PollRate)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			w.scan()
		}
	}
}

func (w *Watcher) scan() {
	files, err := filepath.Glob(filepath.Join(w.Dir, w.Pattern))
	if err != nil {
		log.Printf("watcher glob error: %v", err)
		return
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	// Calculate minimum age for a file to be considered complete
	minAge := time.Duration(w.ChunkSeconds) * time.Second
	if minAge == 0 {
		minAge = 30 * time.Second // Default to 30 seconds
	}

	for _, f := range files {
		if w.seen[f] {
			continue
		}

		// Check if file is old enough to be complete
		info, err := os.Stat(f)
		if err != nil {
			continue
		}
		fileAge := time.Since(info.ModTime())
		if fileAge < minAge {
			// File is still being written, skip for now
			continue
		}

		w.seen[f] = true

		// Non-blocking send with context check
		select {
		case w.Chunks <- f:
		case <-w.ctx.Done():
			return
		case <-time.After(5 * time.Second):
			log.Printf("watcher: slow consumer, skipping chunk %s", f)
		}
	}
}
