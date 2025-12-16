// ABOUTME: RTSP audio capture using ffmpeg subprocess.
// ABOUTME: Converts stream to 16kHz mono WAV chunks for whisper.cpp.

package capture

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type Capturer struct {
	StreamName   string
	URL          string
	ChunkSeconds int
	OutputDir    string

	cmd *exec.Cmd
}

func (c *Capturer) Start(ctx context.Context) error {
	if err := os.MkdirAll(c.OutputDir, 0755); err != nil {
		return fmt.Errorf("creating output dir: %w", err)
	}

	args := c.buildFFmpegArgs()
	c.cmd = exec.CommandContext(ctx, "ffmpeg", args...)
	c.cmd.Stderr = os.Stderr // Show ffmpeg errors

	if err := c.cmd.Start(); err != nil {
		return fmt.Errorf("starting ffmpeg: %w", err)
	}

	return c.cmd.Wait()
}

func (c *Capturer) Stop() error {
	if c.cmd != nil && c.cmd.Process != nil {
		return c.cmd.Process.Signal(os.Interrupt)
	}
	return nil
}

func (c *Capturer) buildFFmpegArgs() []string {
	outputPattern := c.chunkFilePattern()

	return []string{
		"-rtsp_transport", "tcp",
		"-i", c.URL,
		"-vn",                    // No video
		"-acodec", "pcm_s16le",   // PCM 16-bit little-endian
		"-ar", "16000",           // 16kHz for whisper
		"-ac", "1",               // Mono
		"-f", "segment",          // Segment muxer
		"-segment_time", fmt.Sprintf("%d", c.ChunkSeconds),
		"-segment_format", "wav",
		"-strftime", "1",         // Use strftime for filenames
		"-reset_timestamps", "1",
		outputPattern,
	}
}

func (c *Capturer) chunkFilePattern() string {
	// Pattern: streamname-2024-12-16-15-04-05.wav
	return filepath.Join(c.OutputDir, c.StreamName+"-%Y-%m-%d-%H-%M-%S.wav")
}

func (c *Capturer) OutputPattern() string {
	return c.chunkFilePattern()
}
