// ABOUTME: RTSP audio capture using ffmpeg subprocess.
// ABOUTME: Converts stream to 16kHz mono WAV chunks for whisper.cpp.

package capture

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

type Capturer struct {
	StreamName   string
	URL          string
	ChunkSeconds int
	OutputDir    string

	// Audio preprocessing options
	EnableHighPass  bool // High-pass filter at 80Hz (removes HVAC rumble)
	EnableNormalize bool // Loudness normalization
	EnableRNNoise   bool // ML-based noise suppression (requires rnnoise)
	EnableBoost     bool // Amplify quiet speech (compressor + gain)

	cmd *exec.Cmd
}

func (c *Capturer) Start(ctx context.Context) error {
	if err := os.MkdirAll(c.OutputDir, 0755); err != nil {
		return fmt.Errorf("creating output dir: %w", err)
	}

	args := c.buildFFmpegArgs()
	c.cmd = exec.Command("ffmpeg", args...)
	c.cmd.Stderr = os.Stderr // Show ffmpeg errors

	if err := c.cmd.Start(); err != nil {
		return fmt.Errorf("starting ffmpeg: %w", err)
	}

	// Wait for either context cancellation or process exit
	done := make(chan error, 1)
	go func() {
		done <- c.cmd.Wait()
	}()

	select {
	case <-ctx.Done():
		// Graceful shutdown: send SIGINT first to let ffmpeg finalize segments
		if c.cmd.Process != nil {
			c.cmd.Process.Signal(syscall.SIGINT)
			// Give ffmpeg up to 3 seconds to finish
			select {
			case <-done:
				return ctx.Err()
			case <-time.After(3 * time.Second):
				// Force kill if still running
				c.cmd.Process.Kill()
			}
		}
		return ctx.Err()
	case err := <-done:
		return err
	}
}

func (c *Capturer) Stop() error {
	if c.cmd != nil && c.cmd.Process != nil {
		return c.cmd.Process.Signal(os.Interrupt)
	}
	return nil
}

func (c *Capturer) buildFFmpegArgs() []string {
	outputPattern := c.chunkFilePattern()

	args := []string{
		"-loglevel", "warning", // Suppress info/debug logs
		"-rtsp_transport", "tcp",
		"-i", c.URL,
		"-vn", // No video
	}

	// Build audio filter chain for noise reduction
	filters := c.buildAudioFilters()
	if filters != "" {
		args = append(args, "-af", filters)
	}

	args = append(args,
		"-acodec", "pcm_s16le", // PCM 16-bit little-endian
		"-ar", "16000",         // 16kHz for whisper
		"-ac", "1",             // Mono
		"-f", "segment",        // Segment muxer
		"-segment_time", fmt.Sprintf("%d", c.ChunkSeconds),
		"-segment_format", "wav",
		"-strftime", "1",         // Use strftime for filenames
		"-reset_timestamps", "1",
		outputPattern,
	)

	return args
}

func (c *Capturer) buildAudioFilters() string {
	var filters []string

	// High-pass filter: removes low-frequency rumble (HVAC, heater, traffic)
	// 80Hz cutoff with gentle slope
	if c.EnableHighPass {
		filters = append(filters, "highpass=f=80")
	}

	// RNNoise: ML-based noise suppression
	// Uses model from project's models directory
	if c.EnableRNNoise {
		// Try common model locations
		modelPaths := []string{
			"models/rnnoise-model.rnnn",
			"/Users/harper/Public/src/2389/scribe/models/rnnoise-model.rnnn",
		}
		for _, mp := range modelPaths {
			if _, err := os.Stat(mp); err == nil {
				filters = append(filters, fmt.Sprintf("arnndn=m=%s", mp))
				break
			}
		}
	}

	// Boost: amplify quiet speech from distant mics
	// Uses compressor to reduce dynamic range (quiet sounds become louder)
	// then applies gain boost. Good for far-away IP camera mics.
	if c.EnableBoost {
		// acompressor: threshold=-25dB, ratio=4:1, makeup gain=12dB
		// This aggressively boosts quiet speech while limiting loud sounds
		filters = append(filters, "acompressor=threshold=-25dB:ratio=4:makeup=12dB:attack=5:release=50")
	}

	// Loudness normalization: consistent volume levels
	// Applied after boost to ensure final output is at standard level
	if c.EnableNormalize {
		filters = append(filters, "loudnorm=I=-16:TP=-1.5:LRA=11")
	}

	if len(filters) == 0 {
		return ""
	}

	// Join filters with comma
	result := filters[0]
	for i := 1; i < len(filters); i++ {
		result += "," + filters[i]
	}
	return result
}

func (c *Capturer) chunkFilePattern() string {
	// Pattern: streamname-2024-12-16-15-04-05.wav
	return filepath.Join(c.OutputDir, c.StreamName+"-%Y-%m-%d-%H-%M-%S.wav")
}

func (c *Capturer) OutputPattern() string {
	return c.chunkFilePattern()
}
