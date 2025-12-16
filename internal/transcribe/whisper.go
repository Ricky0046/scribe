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
