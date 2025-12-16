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
