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
