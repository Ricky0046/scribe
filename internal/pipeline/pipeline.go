// ABOUTME: Pipeline orchestrates capture, transcription, and output.
// ABOUTME: Runs one pipeline per stream, connecting stages via channels.

package pipeline

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"time"

	"github.com/2389/scribe/internal/capture"
	"github.com/2389/scribe/internal/config"
	"github.com/2389/scribe/internal/output"
	"github.com/2389/scribe/internal/transcribe"
)

type Pipeline struct {
	Stream       config.Stream
	ChunkDir     string
	ChunkSeconds int
	Transcriber  *transcribe.Transcriber
	Outputs      []output.Writer
}

func (p *Pipeline) Run(ctx context.Context) error {
	// Create chunk channel
	chunks := make(chan string, 10)

	// Start watcher
	watcher := &capture.Watcher{
		Dir:      filepath.Join(p.ChunkDir, p.Stream.Name),
		Pattern:  "*.wav",
		Chunks:   chunks,
		PollRate: time.Second,
	}

	// Start capturer
	capturer := &capture.Capturer{
		StreamName:   p.Stream.Name,
		URL:          p.Stream.URL,
		ChunkSeconds: p.ChunkSeconds,
		OutputDir:    filepath.Join(p.ChunkDir, p.Stream.Name),
	}

	// Run capture in goroutine
	captureCtx, cancelCapture := context.WithCancel(ctx)
	defer cancelCapture()

	go func() {
		if err := capturer.Start(captureCtx); err != nil {
			log.Printf("[%s] capture error: %v", p.Stream.Name, err)
		}
	}()

	// Run watcher in goroutine
	go func() {
		watcher.Watch(ctx)
	}()

	// Process chunks
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case chunkPath := <-chunks:
			if err := p.processChunk(chunkPath); err != nil {
				log.Printf("[%s] process error: %v", p.Stream.Name, err)
			}
		}
	}
}

func (p *Pipeline) processChunk(chunkPath string) error {
	if p.Transcriber == nil {
		return fmt.Errorf("transcriber not initialized")
	}

	result, err := p.Transcriber.Transcribe(chunkPath, p.Stream.Name)
	if err != nil {
		return fmt.Errorf("transcription failed: %w", err)
	}

	// Skip empty transcriptions
	if result.Text == "" {
		return nil
	}

	// Write to all outputs
	for _, out := range p.Outputs {
		if err := out.Write(result); err != nil {
			log.Printf("[%s] output error: %v", p.Stream.Name, err)
		}
	}

	return nil
}

func (p *Pipeline) parseChunkPath(path string) (name string, ts time.Time) {
	basename := filepath.Base(path)
	n, tsStr, err := transcribe.ParseChunkFilename(basename)
	if err != nil {
		return p.Stream.Name, time.Now()
	}
	ts, _ = time.Parse("2006-01-02-15-04-05", tsStr)
	return n, ts
}
