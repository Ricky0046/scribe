# Scribe Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a Go service that captures audio from RTSP streams and transcribes using whisper.cpp.

**Architecture:** Pipeline per stream (ffmpeg capture → chunk rotation → whisper transcription → outputs). Goroutine per stream with channels connecting stages. Graceful shutdown via context.

**Tech Stack:** Go 1.22+, ffmpeg (exec), go-whisper (whisper.cpp bindings), SQLite, YAML config

---

## Task 1: Project Initialization

**Files:**
- Create: `go.mod`
- Create: `cmd/scribe/main.go`
- Create: `.gitignore`

**Step 1: Initialize Go module**

Run:
```bash
cd /Users/harper/Public/src/2389/scribe
go mod init github.com/2389/scribe
```

**Step 2: Create basic main.go**

Create `cmd/scribe/main.go`:
```go
// ABOUTME: Entry point for scribe - RTSP audio transcription service.
// ABOUTME: Loads config, initializes pipelines, handles graceful shutdown.

package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	fmt.Println("scribe starting...")
	return nil
}
```

**Step 3: Create .gitignore**

Create `.gitignore`:
```
# Binaries
scribe
*.exe

# Data directories
data/
models/*.bin

# IDE
.idea/
.vscode/
*.swp

# Test artifacts
testdata/*.generated.*
coverage.out
```

**Step 4: Verify it builds and runs**

Run:
```bash
go build -o scribe ./cmd/scribe && ./scribe
```
Expected: "scribe starting..."

**Step 5: Commit**

```bash
git add -A
git commit -m "feat: initialize go project structure"
```

---

## Task 2: Configuration Parsing

**Files:**
- Create: `internal/config/config.go`
- Create: `internal/config/config_test.go`
- Modify: `go.mod` (add gopkg.in/yaml.v3)

**Step 1: Write failing test for config parsing**

Create `internal/config/config_test.go`:
```go
// ABOUTME: Tests for configuration loading and validation.
// ABOUTME: Covers valid configs, missing fields, and invalid YAML.

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig_ValidConfig(t *testing.T) {
	content := `
streams:
  - name: front-door
    url: rtsp://192.168.1.100:554/stream1
  - name: garage
    url: rtsp://192.168.1.101:554/stream1

chunk_seconds: 30
model: models/ggml-base.en.bin

outputs:
  - type: file
  - type: sqlite
`
	path := writeTestConfig(t, content)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(cfg.Streams) != 2 {
		t.Errorf("expected 2 streams, got %d", len(cfg.Streams))
	}
	if cfg.Streams[0].Name != "front-door" {
		t.Errorf("expected stream name 'front-door', got %q", cfg.Streams[0].Name)
	}
	if cfg.ChunkSeconds != 30 {
		t.Errorf("expected chunk_seconds 30, got %d", cfg.ChunkSeconds)
	}
	if cfg.Model != "models/ggml-base.en.bin" {
		t.Errorf("expected model path, got %q", cfg.Model)
	}
	if len(cfg.Outputs) != 2 {
		t.Errorf("expected 2 outputs, got %d", len(cfg.Outputs))
	}
}

func TestLoadConfig_MissingStreams(t *testing.T) {
	content := `
chunk_seconds: 30
model: models/ggml-base.en.bin
`
	path := writeTestConfig(t, content)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for missing streams")
	}
}

func TestLoadConfig_InvalidYAML(t *testing.T) {
	content := `
streams: [
  invalid yaml here
`
	path := writeTestConfig(t, content)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestLoadConfig_DefaultChunkSeconds(t *testing.T) {
	content := `
streams:
  - name: test
    url: rtsp://localhost/stream
model: models/test.bin
outputs:
  - type: stdout
`
	path := writeTestConfig(t, content)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ChunkSeconds != 30 {
		t.Errorf("expected default chunk_seconds 30, got %d", cfg.ChunkSeconds)
	}
}

func writeTestConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}
	return path
}
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/config/... -v
```
Expected: FAIL (package doesn't exist)

**Step 3: Add yaml dependency**

Run:
```bash
go get gopkg.in/yaml.v3
```

**Step 4: Write implementation**

Create `internal/config/config.go`:
```go
// ABOUTME: Configuration loading and validation for scribe.
// ABOUTME: Parses YAML config with stream definitions, chunk settings, and outputs.

package config

import (
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Streams      []Stream `yaml:"streams"`
	ChunkSeconds int      `yaml:"chunk_seconds"`
	Model        string   `yaml:"model"`
	Outputs      []Output `yaml:"outputs"`
}

type Stream struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

type Output struct {
	Type string `yaml:"type"`
	Path string `yaml:"path,omitempty"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	cfg.setDefaults()

	return &cfg, nil
}

func (c *Config) validate() error {
	if len(c.Streams) == 0 {
		return errors.New("config: at least one stream is required")
	}

	for i, s := range c.Streams {
		if s.Name == "" {
			return fmt.Errorf("config: stream %d missing name", i)
		}
		if s.URL == "" {
			return fmt.Errorf("config: stream %q missing url", s.Name)
		}
	}

	if c.Model == "" {
		return errors.New("config: model path is required")
	}

	if len(c.Outputs) == 0 {
		return errors.New("config: at least one output is required")
	}

	return nil
}

func (c *Config) setDefaults() {
	if c.ChunkSeconds == 0 {
		c.ChunkSeconds = 30
	}
}
```

**Step 5: Run tests to verify they pass**

Run:
```bash
go test ./internal/config/... -v
```
Expected: PASS

**Step 6: Commit**

```bash
git add -A
git commit -m "feat: add configuration parsing with validation"
```

---

## Task 3: RTSP Capture with ffmpeg

**Files:**
- Create: `internal/capture/rtsp.go`
- Create: `internal/capture/rtsp_test.go`

**Step 1: Write failing test for capture command construction**

Create `internal/capture/rtsp_test.go`:
```go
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
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/capture/... -v
```
Expected: FAIL (package doesn't exist)

**Step 3: Write implementation**

Create `internal/capture/rtsp.go`:
```go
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
```

**Step 4: Run tests to verify they pass**

Run:
```bash
go test ./internal/capture/... -v
```
Expected: PASS

**Step 5: Commit**

```bash
git add -A
git commit -m "feat: add RTSP capture with ffmpeg segmentation"
```

---

## Task 4: Chunk Watcher

**Files:**
- Create: `internal/capture/watcher.go`
- Create: `internal/capture/watcher_test.go`

**Step 1: Write failing test for chunk detection**

Create `internal/capture/watcher_test.go`:
```go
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
		Dir:      dir,
		Pattern:  "*.wav",
		Chunks:   chunks,
		PollRate: 100 * time.Millisecond,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go w.Watch(ctx)

	// Give watcher time to start
	time.Sleep(50 * time.Millisecond)

	// Create a chunk file
	chunkPath := filepath.Join(dir, "test-2024-12-16-10-00-00.wav")
	if err := os.WriteFile(chunkPath, []byte("fake wav data"), 0644); err != nil {
		t.Fatalf("failed to create chunk: %v", err)
	}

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
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/capture/... -v -run Watcher
```
Expected: FAIL (Watcher type doesn't exist)

**Step 3: Write implementation**

Create `internal/capture/watcher.go`:
```go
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
```

**Step 4: Run tests to verify they pass**

Run:
```bash
go test ./internal/capture/... -v
```
Expected: PASS

**Step 5: Commit**

```bash
git add -A
git commit -m "feat: add chunk file watcher"
```

---

## Task 5: Whisper Transcription

**Files:**
- Create: `internal/transcribe/whisper.go`
- Create: `internal/transcribe/whisper_test.go`
- Create: `internal/transcribe/types.go`

**Step 1: Write types**

Create `internal/transcribe/types.go`:
```go
// ABOUTME: Types for transcription results.
// ABOUTME: Transcript contains timestamped text segments.

package transcribe

import "time"

type Transcript struct {
	StreamName string
	ChunkPath  string
	StartTime  time.Time
	Segments   []Segment
	Text       string
}

type Segment struct {
	Start time.Duration
	End   time.Duration
	Text  string
}
```

**Step 2: Write failing test**

Create `internal/transcribe/whisper_test.go`:
```go
// ABOUTME: Tests for whisper.cpp transcription wrapper.
// ABOUTME: Tests model loading and transcription of audio files.

package transcribe

import (
	"os"
	"testing"
)

func TestTranscriber_New_MissingModel(t *testing.T) {
	_, err := New("/nonexistent/model.bin")
	if err == nil {
		t.Fatal("expected error for missing model")
	}
}

func TestParseChunkFilename(t *testing.T) {
	tests := []struct {
		filename string
		wantName string
		wantTime string
	}{
		{"front-door-2024-12-16-10-30-00.wav", "front-door", "2024-12-16-10-30-00"},
		{"garage-2024-01-01-00-00-00.wav", "garage", "2024-01-01-00-00-00"},
	}

	for _, tt := range tests {
		name, ts, err := ParseChunkFilename(tt.filename)
		if err != nil {
			t.Errorf("ParseChunkFilename(%q) error: %v", tt.filename, err)
			continue
		}
		if name != tt.wantName {
			t.Errorf("ParseChunkFilename(%q) name = %q, want %q", tt.filename, name, tt.wantName)
		}
		if ts != tt.wantTime {
			t.Errorf("ParseChunkFilename(%q) time = %q, want %q", tt.filename, ts, tt.wantTime)
		}
	}
}

func TestTranscriber_Transcribe_Integration(t *testing.T) {
	modelPath := os.Getenv("WHISPER_MODEL")
	if modelPath == "" {
		t.Skip("WHISPER_MODEL not set, skipping integration test")
	}

	testAudio := os.Getenv("TEST_AUDIO")
	if testAudio == "" {
		t.Skip("TEST_AUDIO not set, skipping integration test")
	}

	tr, err := New(modelPath)
	if err != nil {
		t.Fatalf("failed to create transcriber: %v", err)
	}
	defer tr.Close()

	result, err := tr.Transcribe(testAudio, "test-stream")
	if err != nil {
		t.Fatalf("transcription failed: %v", err)
	}

	if result.Text == "" {
		t.Error("expected non-empty transcription")
	}
}
```

**Step 3: Run test to verify it fails**

Run:
```bash
go test ./internal/transcribe/... -v
```
Expected: FAIL (package doesn't exist)

**Step 4: Add go-whisper dependency**

Run:
```bash
go get github.com/ggerganov/whisper.cpp/bindings/go/pkg/whisper
```

Note: If this fails, we'll use exec-based approach as fallback.

**Step 5: Write implementation**

Create `internal/transcribe/whisper.go`:
```go
// ABOUTME: Whisper.cpp transcription wrapper.
// ABOUTME: Loads model once, transcribes WAV files to text.

package transcribe

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Transcriber wraps whisper.cpp for audio transcription.
// For now, uses whisper-cpp CLI. Can upgrade to go bindings later.
type Transcriber struct {
	modelPath string
}

func New(modelPath string) (*Transcriber, error) {
	if _, err := os.Stat(modelPath); err != nil {
		return nil, fmt.Errorf("model not found: %w", err)
	}
	return &Transcriber{modelPath: modelPath}, nil
}

func (t *Transcriber) Close() error {
	return nil
}

func (t *Transcriber) Transcribe(audioPath, streamName string) (*Transcript, error) {
	// Parse timestamp from filename
	basename := filepath.Base(audioPath)
	_, tsStr, err := ParseChunkFilename(basename)
	if err != nil {
		// Use current time if parsing fails
		tsStr = time.Now().Format("2006-01-02-15-04-05")
	}

	startTime, _ := time.Parse("2006-01-02-15-04-05", tsStr)

	// For now, return placeholder - actual whisper integration in next task
	return &Transcript{
		StreamName: streamName,
		ChunkPath:  audioPath,
		StartTime:  startTime,
		Text:       "", // Will be filled by actual transcription
	}, nil
}

func (t *Transcriber) ModelPath() string {
	return t.modelPath
}

// ParseChunkFilename extracts stream name and timestamp from chunk filename.
// Expected format: streamname-YYYY-MM-DD-HH-MM-SS.wav
func ParseChunkFilename(filename string) (name, timestamp string, err error) {
	// Remove extension
	base := strings.TrimSuffix(filename, filepath.Ext(filename))

	// Match timestamp pattern at end
	re := regexp.MustCompile(`^(.+)-(\d{4}-\d{2}-\d{2}-\d{2}-\d{2}-\d{2})$`)
	matches := re.FindStringSubmatch(base)
	if len(matches) != 3 {
		return "", "", errors.New("invalid chunk filename format")
	}

	return matches[1], matches[2], nil
}
```

**Step 6: Run tests to verify they pass**

Run:
```bash
go test ./internal/transcribe/... -v
```
Expected: PASS (unit tests pass, integration skipped without env vars)

**Step 7: Commit**

```bash
git add -A
git commit -m "feat: add whisper transcription scaffolding"
```

---

## Task 6: Whisper CLI Integration

**Files:**
- Modify: `internal/transcribe/whisper.go`
- Modify: `internal/transcribe/whisper_test.go`

**Step 1: Add CLI-based transcription test**

Add to `internal/transcribe/whisper_test.go`:
```go
func TestTranscriber_WhisperCLI(t *testing.T) {
	// Check if whisper CLI is available
	if _, err := exec.LookPath("whisper-cpp"); err != nil {
		// Try alternative names
		if _, err := exec.LookPath("whisper"); err != nil {
			if _, err := exec.LookPath("main"); err != nil {
				t.Skip("whisper CLI not found in PATH")
			}
		}
	}

	modelPath := os.Getenv("WHISPER_MODEL")
	if modelPath == "" {
		t.Skip("WHISPER_MODEL not set")
	}

	// Create a simple test WAV (silence)
	testDir := t.TempDir()
	testWav := filepath.Join(testDir, "test-2024-12-16-10-00-00.wav")

	// Generate 1 second of silence using ffmpeg
	cmd := exec.Command("ffmpeg", "-f", "lavfi", "-i", "anullsrc=r=16000:cl=mono", "-t", "1", "-y", testWav)
	if err := cmd.Run(); err != nil {
		t.Skipf("ffmpeg not available: %v", err)
	}

	tr, err := New(modelPath)
	if err != nil {
		t.Fatalf("failed to create transcriber: %v", err)
	}

	result, err := tr.Transcribe(testWav, "test")
	if err != nil {
		t.Fatalf("transcription failed: %v", err)
	}

	t.Logf("Transcription result: %q", result.Text)
}
```

Add import: `"os/exec"`

**Step 2: Update implementation to use whisper CLI**

Update `internal/transcribe/whisper.go`:
```go
// ABOUTME: Whisper.cpp transcription wrapper using CLI.
// ABOUTME: Loads model once, transcribes WAV files to text via whisper-cpp.

package transcribe

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Transcriber struct {
	modelPath  string
	whisperBin string
}

func New(modelPath string) (*Transcriber, error) {
	if _, err := os.Stat(modelPath); err != nil {
		return nil, fmt.Errorf("model not found: %w", err)
	}

	// Find whisper binary
	whisperBin := findWhisperBinary()
	if whisperBin == "" {
		return nil, errors.New("whisper-cpp binary not found in PATH (tried: whisper-cpp, whisper, main)")
	}

	return &Transcriber{
		modelPath:  modelPath,
		whisperBin: whisperBin,
	}, nil
}

func findWhisperBinary() string {
	names := []string{"whisper-cpp", "whisper", "main"}
	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

func (t *Transcriber) Close() error {
	return nil
}

func (t *Transcriber) Transcribe(audioPath, streamName string) (*Transcript, error) {
	basename := filepath.Base(audioPath)
	_, tsStr, err := ParseChunkFilename(basename)
	if err != nil {
		tsStr = time.Now().Format("2006-01-02-15-04-05")
	}
	startTime, _ := time.Parse("2006-01-02-15-04-05", tsStr)

	// Run whisper-cpp
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(t.whisperBin,
		"-m", t.modelPath,
		"-f", audioPath,
		"--no-timestamps",
		"-otxt",
	)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("whisper failed: %w: %s", err, stderr.String())
	}

	text := strings.TrimSpace(stdout.String())

	return &Transcript{
		StreamName: streamName,
		ChunkPath:  audioPath,
		StartTime:  startTime,
		Text:       text,
	}, nil
}

func (t *Transcriber) ModelPath() string {
	return t.modelPath
}

func ParseChunkFilename(filename string) (name, timestamp string, err error) {
	base := strings.TrimSuffix(filename, filepath.Ext(filename))
	re := regexp.MustCompile(`^(.+)-(\d{4}-\d{2}-\d{2}-\d{2}-\d{2}-\d{2})$`)
	matches := re.FindStringSubmatch(base)
	if len(matches) != 3 {
		return "", "", errors.New("invalid chunk filename format")
	}
	return matches[1], matches[2], nil
}
```

**Step 3: Run tests**

Run:
```bash
go test ./internal/transcribe/... -v
```
Expected: Unit tests PASS, CLI test skipped if whisper not installed

**Step 4: Commit**

```bash
git add -A
git commit -m "feat: integrate whisper-cpp CLI for transcription"
```

---

## Task 7: File Output Handler

**Files:**
- Create: `internal/output/file.go`
- Create: `internal/output/file_test.go`
- Create: `internal/output/output.go`

**Step 1: Define output interface**

Create `internal/output/output.go`:
```go
// ABOUTME: Output interface for transcription results.
// ABOUTME: Implementations write transcripts to various destinations.

package output

import "github.com/2389/scribe/internal/transcribe"

type Writer interface {
	Write(t *transcribe.Transcript) error
	Close() error
}
```

**Step 2: Write failing test for file output**

Create `internal/output/file_test.go`:
```go
// ABOUTME: Tests for file output handler.
// ABOUTME: Verifies transcript files are written correctly.

package output

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/2389/scribe/internal/transcribe"
)

func TestFileWriter_Write(t *testing.T) {
	dir := t.TempDir()

	w, err := NewFileWriter(dir)
	if err != nil {
		t.Fatalf("failed to create writer: %v", err)
	}
	defer w.Close()

	transcript := &transcribe.Transcript{
		StreamName: "front-door",
		ChunkPath:  "/tmp/front-door-2024-12-16-10-30-00.wav",
		StartTime:  time.Date(2024, 12, 16, 10, 30, 0, 0, time.UTC),
		Text:       "Hello, this is a test transcription.",
	}

	if err := w.Write(transcript); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	// Check file was created
	expectedDir := filepath.Join(dir, "front-door", "2024-12-16")
	files, err := os.ReadDir(expectedDir)
	if err != nil {
		t.Fatalf("failed to read output dir: %v", err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}

	content, err := os.ReadFile(filepath.Join(expectedDir, files[0].Name()))
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	if !strings.Contains(string(content), "Hello, this is a test") {
		t.Errorf("expected transcript text in file, got: %s", content)
	}
}

func TestFileWriter_CreatesDirectories(t *testing.T) {
	dir := t.TempDir()
	deepDir := filepath.Join(dir, "nested", "path")

	w, err := NewFileWriter(deepDir)
	if err != nil {
		t.Fatalf("failed to create writer: %v", err)
	}
	defer w.Close()

	transcript := &transcribe.Transcript{
		StreamName: "test",
		StartTime:  time.Now(),
		Text:       "test",
	}

	if err := w.Write(transcript); err != nil {
		t.Fatalf("write failed: %v", err)
	}
}
```

**Step 3: Run test to verify it fails**

Run:
```bash
go test ./internal/output/... -v
```
Expected: FAIL

**Step 4: Write implementation**

Create `internal/output/file.go`:
```go
// ABOUTME: File output handler for transcripts.
// ABOUTME: Writes transcripts to text files organized by stream and date.

package output

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/2389/scribe/internal/transcribe"
)

type FileWriter struct {
	baseDir string
}

func NewFileWriter(baseDir string) (*FileWriter, error) {
	return &FileWriter{baseDir: baseDir}, nil
}

func (w *FileWriter) Write(t *transcribe.Transcript) error {
	// Create directory: baseDir/streamName/YYYY-MM-DD/
	dateStr := t.StartTime.Format("2006-01-02")
	dir := filepath.Join(w.baseDir, t.StreamName, dateStr)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating output dir: %w", err)
	}

	// Filename: HH-MM-SS.txt
	timeStr := t.StartTime.Format("15-04-05")
	filename := filepath.Join(dir, timeStr+".txt")

	content := fmt.Sprintf("[%s] %s\n\n%s\n",
		t.StartTime.Format("2006-01-02 15:04:05"),
		t.StreamName,
		t.Text,
	)

	if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
		return fmt.Errorf("writing transcript: %w", err)
	}

	return nil
}

func (w *FileWriter) Close() error {
	return nil
}
```

**Step 5: Run tests to verify they pass**

Run:
```bash
go test ./internal/output/... -v
```
Expected: PASS

**Step 6: Commit**

```bash
git add -A
git commit -m "feat: add file output handler for transcripts"
```

---

## Task 8: SQLite Output Handler

**Files:**
- Create: `internal/output/sqlite.go`
- Create: `internal/output/sqlite_test.go`

**Step 1: Add SQLite dependency**

Run:
```bash
go get modernc.org/sqlite
```

**Step 2: Write failing test**

Create `internal/output/sqlite_test.go`:
```go
// ABOUTME: Tests for SQLite output handler.
// ABOUTME: Verifies transcripts are stored in database correctly.

package output

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/2389/scribe/internal/transcribe"
	_ "modernc.org/sqlite"
)

func TestSQLiteWriter_Write(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")

	w, err := NewSQLiteWriter(dbPath)
	if err != nil {
		t.Fatalf("failed to create writer: %v", err)
	}
	defer w.Close()

	transcript := &transcribe.Transcript{
		StreamName: "front-door",
		ChunkPath:  "/tmp/front-door-2024-12-16-10-30-00.wav",
		StartTime:  time.Date(2024, 12, 16, 10, 30, 0, 0, time.UTC),
		Text:       "Hello from the front door.",
	}

	if err := w.Write(transcript); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	// Verify data in database
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM transcripts").Scan(&count)
	if err != nil {
		t.Fatalf("failed to query: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 row, got %d", count)
	}

	var text, stream string
	err = db.QueryRow("SELECT stream_name, text FROM transcripts").Scan(&stream, &text)
	if err != nil {
		t.Fatalf("failed to query row: %v", err)
	}
	if stream != "front-door" {
		t.Errorf("expected stream 'front-door', got %q", stream)
	}
	if text != "Hello from the front door." {
		t.Errorf("expected text, got %q", text)
	}
}

func TestSQLiteWriter_MultipleWrites(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")

	w, err := NewSQLiteWriter(dbPath)
	if err != nil {
		t.Fatalf("failed to create writer: %v", err)
	}
	defer w.Close()

	for i := 0; i < 5; i++ {
		transcript := &transcribe.Transcript{
			StreamName: "test",
			StartTime:  time.Now().Add(time.Duration(i) * time.Minute),
			Text:       "Test message",
		}
		if err := w.Write(transcript); err != nil {
			t.Fatalf("write %d failed: %v", i, err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	var count int
	db.QueryRow("SELECT COUNT(*) FROM transcripts").Scan(&count)
	if count != 5 {
		t.Errorf("expected 5 rows, got %d", count)
	}
}
```

**Step 3: Run test to verify it fails**

Run:
```bash
go test ./internal/output/... -v -run SQLite
```
Expected: FAIL

**Step 4: Write implementation**

Create `internal/output/sqlite.go`:
```go
// ABOUTME: SQLite output handler for transcripts.
// ABOUTME: Stores transcripts in searchable database with timestamps.

package output

import (
	"database/sql"
	"fmt"

	"github.com/2389/scribe/internal/transcribe"
	_ "modernc.org/sqlite"
)

type SQLiteWriter struct {
	db *sql.DB
}

func NewSQLiteWriter(dbPath string) (*SQLiteWriter, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	if err := createSchema(db); err != nil {
		db.Close()
		return nil, err
	}

	return &SQLiteWriter{db: db}, nil
}

func createSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS transcripts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		stream_name TEXT NOT NULL,
		chunk_path TEXT,
		start_time DATETIME NOT NULL,
		text TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_stream_time ON transcripts(stream_name, start_time);
	`
	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("creating schema: %w", err)
	}
	return nil
}

func (w *SQLiteWriter) Write(t *transcribe.Transcript) error {
	_, err := w.db.Exec(
		`INSERT INTO transcripts (stream_name, chunk_path, start_time, text) VALUES (?, ?, ?, ?)`,
		t.StreamName,
		t.ChunkPath,
		t.StartTime,
		t.Text,
	)
	if err != nil {
		return fmt.Errorf("inserting transcript: %w", err)
	}
	return nil
}

func (w *SQLiteWriter) Close() error {
	return w.db.Close()
}
```

**Step 5: Run tests to verify they pass**

Run:
```bash
go test ./internal/output/... -v
```
Expected: PASS

**Step 6: Commit**

```bash
git add -A
git commit -m "feat: add SQLite output handler for transcripts"
```

---

## Task 9: Stdout Output Handler

**Files:**
- Create: `internal/output/stdout.go`
- Create: `internal/output/stdout_test.go`

**Step 1: Write failing test**

Create `internal/output/stdout_test.go`:
```go
// ABOUTME: Tests for stdout output handler.
// ABOUTME: Verifies transcripts are written to stdout correctly.

package output

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/2389/scribe/internal/transcribe"
)

func TestStdoutWriter_Write(t *testing.T) {
	var buf bytes.Buffer

	w := NewStdoutWriter(&buf)

	transcript := &transcribe.Transcript{
		StreamName: "garage",
		StartTime:  time.Date(2024, 12, 16, 14, 30, 0, 0, time.UTC),
		Text:       "Someone is in the garage.",
	}

	if err := w.Write(transcript); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	output := buf.String()

	if !strings.Contains(output, "garage") {
		t.Errorf("expected stream name in output: %s", output)
	}
	if !strings.Contains(output, "Someone is in the garage") {
		t.Errorf("expected transcript text in output: %s", output)
	}
	if !strings.Contains(output, "2024-12-16") {
		t.Errorf("expected date in output: %s", output)
	}
}
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/output/... -v -run Stdout
```
Expected: FAIL

**Step 3: Write implementation**

Create `internal/output/stdout.go`:
```go
// ABOUTME: Stdout output handler for transcripts.
// ABOUTME: Prints transcripts to stdout for piping to other tools.

package output

import (
	"fmt"
	"io"
	"os"

	"github.com/2389/scribe/internal/transcribe"
)

type StdoutWriter struct {
	w io.Writer
}

func NewStdoutWriter(w io.Writer) *StdoutWriter {
	if w == nil {
		w = os.Stdout
	}
	return &StdoutWriter{w: w}
}

func (w *StdoutWriter) Write(t *transcribe.Transcript) error {
	_, err := fmt.Fprintf(w.w, "[%s] %s: %s\n",
		t.StartTime.Format("2006-01-02 15:04:05"),
		t.StreamName,
		t.Text,
	)
	return err
}

func (w *StdoutWriter) Close() error {
	return nil
}
```

**Step 4: Run tests to verify they pass**

Run:
```bash
go test ./internal/output/... -v
```
Expected: PASS

**Step 5: Commit**

```bash
git add -A
git commit -m "feat: add stdout output handler for transcripts"
```

---

## Task 10: Pipeline Orchestration

**Files:**
- Create: `internal/pipeline/pipeline.go`
- Create: `internal/pipeline/pipeline_test.go`

**Step 1: Write failing test**

Create `internal/pipeline/pipeline_test.go`:
```go
// ABOUTME: Tests for pipeline orchestration.
// ABOUTME: Verifies capture→transcribe→output flow works correctly.

package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/2389/scribe/internal/config"
)

func TestPipeline_ProcessChunk(t *testing.T) {
	// Create a test chunk file
	dir := t.TempDir()
	chunkPath := filepath.Join(dir, "test-2024-12-16-10-00-00.wav")

	// Create a minimal WAV file (just for parsing test)
	if err := os.WriteFile(chunkPath, []byte("RIFF"), 0644); err != nil {
		t.Fatalf("failed to create chunk: %v", err)
	}

	// Create pipeline without actual whisper model
	p := &Pipeline{
		Stream: config.Stream{
			Name: "test",
			URL:  "rtsp://localhost/test",
		},
		ChunkDir: dir,
	}

	// Test chunk filename parsing through pipeline
	name, ts := p.parseChunkPath(chunkPath)
	if name != "test" {
		t.Errorf("expected name 'test', got %q", name)
	}
	if ts.IsZero() {
		t.Error("expected valid timestamp")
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
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/pipeline/... -v
```
Expected: FAIL

**Step 3: Write implementation**

Create `internal/pipeline/pipeline.go`:
```go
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
```

**Step 4: Run tests to verify they pass**

Run:
```bash
go test ./internal/pipeline/... -v
```
Expected: PASS

**Step 5: Commit**

```bash
git add -A
git commit -m "feat: add pipeline orchestration for capture→transcribe→output"
```

---

## Task 11: Main CLI Integration

**Files:**
- Modify: `cmd/scribe/main.go`

**Step 1: Update main.go with full CLI**

Update `cmd/scribe/main.go`:
```go
// ABOUTME: Entry point for scribe - RTSP audio transcription service.
// ABOUTME: Loads config, initializes pipelines, handles graceful shutdown.

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/2389/scribe/internal/config"
	"github.com/2389/scribe/internal/output"
	"github.com/2389/scribe/internal/pipeline"
	"github.com/2389/scribe/internal/transcribe"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "config.yaml", "path to config file")
	dataDir := flag.String("data", "data", "path to data directory")
	flag.Parse()

	// Load config
	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	log.Printf("loaded config: %d streams, %d outputs", len(cfg.Streams), len(cfg.Outputs))

	// Initialize transcriber
	tr, err := transcribe.New(cfg.Model)
	if err != nil {
		return fmt.Errorf("initializing transcriber: %w", err)
	}
	defer tr.Close()

	// Initialize outputs
	outputs, err := initOutputs(cfg.Outputs, *dataDir)
	if err != nil {
		return fmt.Errorf("initializing outputs: %w", err)
	}
	defer closeOutputs(outputs)

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Printf("received signal %v, shutting down...", sig)
		cancel()
	}()

	// Start pipelines
	var wg sync.WaitGroup
	for _, stream := range cfg.Streams {
		wg.Add(1)
		go func(s config.Stream) {
			defer wg.Done()
			p := &pipeline.Pipeline{
				Stream:       s,
				ChunkDir:     filepath.Join(*dataDir, "audio"),
				ChunkSeconds: cfg.ChunkSeconds,
				Transcriber:  tr,
				Outputs:      outputs,
			}
			log.Printf("[%s] starting pipeline", s.Name)
			if err := p.Run(ctx); err != nil && err != context.Canceled {
				log.Printf("[%s] pipeline error: %v", s.Name, err)
			}
			log.Printf("[%s] pipeline stopped", s.Name)
		}(stream)
	}

	log.Printf("scribe running with %d streams", len(cfg.Streams))
	wg.Wait()
	log.Println("scribe stopped")

	return nil
}

func initOutputs(cfgOutputs []config.Output, dataDir string) ([]output.Writer, error) {
	var outputs []output.Writer

	for _, o := range cfgOutputs {
		switch o.Type {
		case "file":
			path := o.Path
			if path == "" {
				path = filepath.Join(dataDir, "transcripts")
			}
			w, err := output.NewFileWriter(path)
			if err != nil {
				return nil, err
			}
			outputs = append(outputs, w)

		case "sqlite":
			path := o.Path
			if path == "" {
				path = filepath.Join(dataDir, "scribe.db")
			}
			w, err := output.NewSQLiteWriter(path)
			if err != nil {
				return nil, err
			}
			outputs = append(outputs, w)

		case "stdout":
			outputs = append(outputs, output.NewStdoutWriter(nil))

		default:
			return nil, fmt.Errorf("unknown output type: %s", o.Type)
		}
	}

	return outputs, nil
}

func closeOutputs(outputs []output.Writer) {
	for _, o := range outputs {
		o.Close()
	}
}
```

**Step 2: Verify it builds**

Run:
```bash
go build -o scribe ./cmd/scribe
```
Expected: Builds successfully

**Step 3: Commit**

```bash
git add -A
git commit -m "feat: integrate CLI with config, pipelines, and outputs"
```

---

## Task 12: Health Endpoint

**Files:**
- Create: `internal/health/health.go`
- Create: `internal/health/health_test.go`

**Step 1: Write failing test**

Create `internal/health/health_test.go`:
```go
// ABOUTME: Tests for health monitoring endpoint.
// ABOUTME: Verifies stream health reporting works correctly.

package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthHandler(t *testing.T) {
	h := NewHealthMonitor()
	h.UpdateStream("front-door", StatusRunning, 10, 10, 0)
	h.UpdateStream("garage", StatusReconnecting, 5, 4, 1)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp HealthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if len(resp.Streams) != 2 {
		t.Errorf("expected 2 streams, got %d", len(resp.Streams))
	}
}

func TestHealthMonitor_UpdateStream(t *testing.T) {
	h := NewHealthMonitor()

	h.UpdateStream("test", StatusRunning, 5, 5, 0)

	status := h.GetStream("test")
	if status == nil {
		t.Fatal("expected stream status")
	}
	if status.Status != StatusRunning {
		t.Errorf("expected running, got %s", status.Status)
	}
	if status.ChunksTotal != 5 {
		t.Errorf("expected 5 chunks, got %d", status.ChunksTotal)
	}
}

func TestHealthResponse_JSON(t *testing.T) {
	h := NewHealthMonitor()
	h.UpdateStream("test", StatusRunning, 1, 1, 0)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected application/json, got %s", contentType)
	}
}

func init() {
	// Ensure time package is used
	_ = time.Now()
}
```

**Step 2: Run test to verify it fails**

Run:
```bash
go test ./internal/health/... -v
```
Expected: FAIL

**Step 3: Write implementation**

Create `internal/health/health.go`:
```go
// ABOUTME: Health monitoring for scribe streams.
// ABOUTME: Exposes HTTP endpoint with stream status and metrics.

package health

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

const (
	StatusRunning      = "running"
	StatusReconnecting = "reconnecting"
	StatusError        = "error"
	StatusStopped      = "stopped"
)

type StreamHealth struct {
	Name             string    `json:"name"`
	Status           string    `json:"status"`
	LastChunk        time.Time `json:"last_chunk,omitempty"`
	ChunksTotal      int64     `json:"chunks_total"`
	TranscriptsTotal int64     `json:"transcripts_total"`
	Errors           int64     `json:"errors"`
}

type HealthResponse struct {
	Status  string                  `json:"status"`
	Streams map[string]StreamHealth `json:"streams"`
}

type HealthMonitor struct {
	mu      sync.RWMutex
	streams map[string]*StreamHealth
}

func NewHealthMonitor() *HealthMonitor {
	return &HealthMonitor{
		streams: make(map[string]*StreamHealth),
	}
}

func (h *HealthMonitor) UpdateStream(name, status string, chunks, transcripts, errors int64) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.streams[name] = &StreamHealth{
		Name:             name,
		Status:           status,
		LastChunk:        time.Now(),
		ChunksTotal:      chunks,
		TranscriptsTotal: transcripts,
		Errors:           errors,
	}
}

func (h *HealthMonitor) GetStream(name string) *StreamHealth {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.streams[name]
}

func (h *HealthMonitor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	// Determine overall status
	overallStatus := "healthy"
	for _, s := range h.streams {
		if s.Status == StatusError {
			overallStatus = "degraded"
			break
		}
	}

	resp := HealthResponse{
		Status:  overallStatus,
		Streams: make(map[string]StreamHealth),
	}

	for name, s := range h.streams {
		resp.Streams[name] = *s
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
```

**Step 4: Run tests to verify they pass**

Run:
```bash
go test ./internal/health/... -v
```
Expected: PASS

**Step 5: Commit**

```bash
git add -A
git commit -m "feat: add health monitoring endpoint"
```

---

## Task 13: Sample Config

**Files:**
- Create: `config.example.yaml`

**Step 1: Create example config**

Create `config.example.yaml`:
```yaml
# Scribe Configuration
# Copy to config.yaml and customize for your setup

streams:
  - name: front-door
    url: rtsp://192.168.1.100:554/stream1
  - name: garage
    url: rtsp://192.168.1.101:554/stream1

# Chunk duration in seconds (default: 30)
chunk_seconds: 30

# Path to whisper.cpp model
# Download from: https://huggingface.co/ggerganov/whisper.cpp
model: models/ggml-base.en.bin

# Output destinations
outputs:
  - type: file      # Write to data/transcripts/
  - type: sqlite    # Store in data/scribe.db
  - type: stdout    # Print to console
```

**Step 2: Commit**

```bash
git add -A
git commit -m "docs: add example configuration file"
```

---

## Task 14: End-to-End Test Setup

**Files:**
- Create: `scripts/test-rtsp-server.sh`
- Create: `testdata/sample.wav`

**Step 1: Create test RTSP server script**

Create `scripts/test-rtsp-server.sh`:
```bash
#!/bin/bash
# ABOUTME: Starts a local RTSP server for testing.
# ABOUTME: Uses ffmpeg to stream a test file over RTSP.

set -e

PORT=${1:-8554}
INPUT=${2:-testdata/sample.wav}

echo "Starting RTSP server on port $PORT with $INPUT"
echo "Stream URL: rtsp://localhost:$PORT/test"

# Loop the input file as an RTSP stream
ffmpeg -re -stream_loop -1 \
    -i "$INPUT" \
    -c:a pcm_s16le -ar 16000 -ac 1 \
    -f rtsp \
    "rtsp://localhost:$PORT/test"
```

**Step 2: Create test audio generation script**

Create `scripts/generate-test-audio.sh`:
```bash
#!/bin/bash
# ABOUTME: Generates test audio files for testing.
# ABOUTME: Creates WAV files with speech synthesis.

set -e

mkdir -p testdata

# Generate 30 seconds of speech-like audio (tone for now)
ffmpeg -f lavfi -i "sine=frequency=440:duration=30" \
    -ar 16000 -ac 1 \
    -y testdata/sample.wav

echo "Created testdata/sample.wav"
```

**Step 3: Make scripts executable and commit**

```bash
chmod +x scripts/*.sh
git add -A
git commit -m "test: add RTSP test server and audio generation scripts"
```

---

## Summary

**Total Tasks:** 14
**Estimated Implementation:** Following TDD, each task is self-contained with tests.

**Key Dependencies to Install:**
1. Go 1.22+
2. ffmpeg (system)
3. whisper.cpp with model files

**Post-Implementation:**
1. Download whisper model: `wget -P models/ https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.en.bin`
2. Copy config: `cp config.example.yaml config.yaml`
3. Edit config with your RTSP URLs
4. Run: `./scribe -config config.yaml`

---

**Plan complete and saved to `docs/plans/2024-12-16-scribe-implementation.md`. Two execution options:**

**1. Subagent-Driven (this session)** - I dispatch fresh subagent per task, review between tasks, fast iteration

**2. Parallel Session (separate)** - Open new session with executing-plans, batch execution with checkpoints

**Which approach?**
