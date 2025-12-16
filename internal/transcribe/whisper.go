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

type TranscriberOptions struct {
	VAD          bool    // Enable voice activity detection
	VADThreshold float64 // VAD threshold (0.0-1.0, default 0.5)
}

type Transcriber struct {
	modelPath  string
	whisperBin string
	options    TranscriberOptions
}

func New(modelPath string) (*Transcriber, error) {
	return NewWithOptions(modelPath, TranscriberOptions{})
}

func NewWithOptions(modelPath string, opts TranscriberOptions) (*Transcriber, error) {
	if _, err := os.Stat(modelPath); err != nil {
		return nil, fmt.Errorf("model not found: %w", err)
	}

	// Find whisper binary
	whisperBin := findWhisperBinary()
	if whisperBin == "" {
		return nil, errors.New("whisper-cpp binary not found in PATH (tried: whisper-cpp, whisper, main)")
	}

	// Set default VAD threshold
	if opts.VAD && opts.VADThreshold == 0 {
		opts.VADThreshold = 0.5
	}

	return &Transcriber{
		modelPath:  modelPath,
		whisperBin: whisperBin,
		options:    opts,
	}, nil
}

func findWhisperBinary() string {
	names := []string{"whisper-cli", "whisper-cpp", "whisper", "main"}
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

	// Build whisper command args
	args := []string{
		"-m", t.modelPath,
		"-f", audioPath,
		"--no-timestamps",
		"-otxt",
	}

	// Add VAD options if enabled
	if t.options.VAD {
		// Try to find VAD model
		vadModelPaths := []string{
			"models/silero-vad.onnx",
			"/Users/harper/Public/src/2389/scribe/models/silero-vad.onnx",
		}
		for _, vmp := range vadModelPaths {
			if _, err := os.Stat(vmp); err == nil {
				args = append(args, "--vad")
				args = append(args, "--vad-model", vmp)
				args = append(args, fmt.Sprintf("--vad-threshold=%.2f", t.options.VADThreshold))
				break
			}
		}
	}

	// Run whisper-cpp
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(t.whisperBin, args...)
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
