// ABOUTME: Pipeline orchestrates capture, transcription, and output.
// ABOUTME: Runs one pipeline per stream, connecting stages via channels.

package pipeline

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/2389/scribe/internal/capture"
	"github.com/2389/scribe/internal/config"
	"github.com/2389/scribe/internal/output"
	"github.com/2389/scribe/internal/transcribe"
)

const (
	chunkBufferSize = 10
	defaultPollRate = time.Second
)

type Pipeline struct {
	Stream       config.Stream
	ChunkDir     string
	ChunkSeconds int
	Transcriber  transcribe.TranscriberInterface
	Outputs      []output.Writer
	CleanupAudio bool // If true, delete audio files after transcription

	// Audio filter options
	AudioFilter config.AudioFilter
}

func (p *Pipeline) Run(ctx context.Context) error {
	// Validate transcriber before starting
	if p.Transcriber == nil {
		return fmt.Errorf("transcriber not initialized")
	}

	// Create chunk channel
	chunks := make(chan string, chunkBufferSize)

	// Start watcher
	watcher := &capture.Watcher{
		Dir:          filepath.Join(p.ChunkDir, p.Stream.Name),
		Pattern:      "*.wav",
		Chunks:       chunks,
		PollRate:     defaultPollRate,
		ChunkSeconds: p.ChunkSeconds,
	}

	// Start capturer with audio filters
	capturer := &capture.Capturer{
		StreamName:      p.Stream.Name,
		URL:             p.Stream.URL,
		ChunkSeconds:    p.ChunkSeconds,
		OutputDir:       filepath.Join(p.ChunkDir, p.Stream.Name),
		EnableHighPass:  p.AudioFilter.HighPass,
		EnableNormalize: p.AudioFilter.Normalize,
		EnableRNNoise:   p.AudioFilter.RNNoise,
		EnableBoost:     p.AudioFilter.Boost,
	}

	// Run capture in goroutine
	captureCtx, cancelCapture := context.WithCancel(ctx)
	defer cancelCapture()

	go func() {
		if err := capturer.Start(captureCtx); err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("[%s] capture error: %v", p.Stream.Name, err)
		}
	}()

	// Run watcher in goroutine
	go func() {
		if err := watcher.Watch(ctx); err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("[%s] watcher error: %v", p.Stream.Name, err)
		}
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
	result, err := p.Transcriber.Transcribe(chunkPath, p.Stream.Name)
	if err != nil {
		return fmt.Errorf("transcription failed: %w", err)
	}

	// Cleanup audio file after transcription if enabled
	if p.CleanupAudio {
		defer func() {
			if rmErr := os.Remove(chunkPath); rmErr != nil {
				log.Printf("[%s] failed to cleanup %s: %v", p.Stream.Name, chunkPath, rmErr)
			}
		}()
	}

	// Skip empty transcriptions
	if result.Text == "" {
		return nil
	}

	// Write to all outputs, track failures
	var writeErrors int
	for _, out := range p.Outputs {
		if err := out.Write(result); err != nil {
			log.Printf("[%s] output error: %v", p.Stream.Name, err)
			writeErrors++
		}
	}

	// If all outputs failed, return an error
	if writeErrors == len(p.Outputs) && len(p.Outputs) > 0 {
		return fmt.Errorf("all %d outputs failed", writeErrors)
	}

	return nil
}
