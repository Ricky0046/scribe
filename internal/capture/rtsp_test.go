// ABOUTME: Tests for RTSP capture using ffmpeg.
// ABOUTME: Tests command construction, chunk filename patterns.

package capture

import (
	"context"
	"strings"
	"testing"
)

func TestCapturer_BuildCommand(t *testing.T) {
	c := &Capturer{
		StreamName:   "front-door",
		URL:          "rtsp://192.168.1.100:554/stream1",
		ChunkSeconds: 30,
		OutputDir:    "/tmp/audio",
	}

	args := c.buildFFmpegArgs()

	// Check input URL
	hasInput := false
	for i, arg := range args {
		if arg == "-i" && i+1 < len(args) && args[i+1] == c.URL {
			hasInput = true
			break
		}
	}
	if !hasInput {
		t.Errorf("expected -i %s in args: %v", c.URL, args)
	}

	// Check output format is WAV 16kHz mono
	argsStr := strings.Join(args, " ")
	if !strings.Contains(argsStr, "-ar 16000") {
		t.Errorf("expected -ar 16000 for whisper compatibility: %v", args)
	}
	if !strings.Contains(argsStr, "-ac 1") {
		t.Errorf("expected -ac 1 for mono audio: %v", args)
	}

	// Check segment time
	if !strings.Contains(argsStr, "-segment_time 30") {
		t.Errorf("expected -segment_time 30: %v", args)
	}
}

func TestCapturer_ChunkPattern(t *testing.T) {
	c := &Capturer{
		StreamName: "garage",
		OutputDir:  "/data/audio",
	}

	pattern := c.chunkFilePattern()

	if !strings.Contains(pattern, "garage") {
		t.Errorf("pattern should contain stream name: %s", pattern)
	}
	if !strings.HasSuffix(pattern, ".wav") {
		t.Errorf("pattern should end with .wav: %s", pattern)
	}
	if !strings.Contains(pattern, "%") {
		t.Errorf("pattern should contain timestamp placeholder: %s", pattern)
	}
}

func TestCapturer_StartStop(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// This test requires ffmpeg installed
	c := &Capturer{
		StreamName:   "test",
		URL:          "rtsp://localhost:8554/test", // won't connect, that's ok
		ChunkSeconds: 5,
		OutputDir:    t.TempDir(),
	}

	ctx, cancel := context.WithCancel(context.Background())

	errCh := make(chan error, 1)
	go func() {
		errCh <- c.Start(ctx)
	}()

	// Cancel immediately - we just want to verify Start/Stop don't panic
	cancel()

	// Should return quickly after cancel
	<-errCh
}
