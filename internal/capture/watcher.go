// ABOUTME: Watches directory for new WAV chunk files.
// ABOUTME: Sends completed chunk paths to channel for transcription.

package capture

import (
	"context"
	"log"
	"path/filepath"
	"sync"
	"time"
)

type Watcher struct {
	Dir      string
	Pattern  string
	Chunks   chan<- string
	PollRate time.Duration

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

	for _, f := range files {
		if !w.seen[f] {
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
}
