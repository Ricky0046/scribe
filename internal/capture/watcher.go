// ABOUTME: Watches directory for new WAV chunk files.
// ABOUTME: Sends completed chunk paths to channel for transcription.

package capture

import (
	"context"
	"path/filepath"
	"time"
)

type Watcher struct {
	Dir      string
	Pattern  string
	Chunks   chan<- string
	PollRate time.Duration

	seen map[string]bool
}

func (w *Watcher) Watch(ctx context.Context) error {
	w.seen = make(map[string]bool)

	// Scan existing files to avoid processing old chunks
	existing, _ := filepath.Glob(filepath.Join(w.Dir, w.Pattern))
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
		return
	}

	for _, f := range files {
		if !w.seen[f] {
			w.seen[f] = true
			w.Chunks <- f
		}
	}
}
