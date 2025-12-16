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
