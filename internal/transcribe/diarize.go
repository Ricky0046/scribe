// ABOUTME: Diarizing transcriber using whisperX Python script.
// ABOUTME: Provides transcription with speaker labels via subprocess.

package transcribe

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type DiarizingTranscriber struct {
	scriptPath  string
	model       string
	device      string
	hfToken     string
	minSpeakers int
	maxSpeakers int
}

type DiarizingOptions struct {
	Model       string // Whisper model (default: base.en)
	Device      string // cpu, cuda, mps (default: cpu)
	HFToken     string // HuggingFace token for pyannote
	MinSpeakers int    // Minimum expected speakers (0 = auto)
	MaxSpeakers int    // Maximum expected speakers (0 = auto)
}

// whisperXOutput represents the JSON output from the diarize.py script.
type whisperXOutput struct {
	Language string `json:"language"`
	Segments []struct {
		Start   float64 `json:"start"`
		End     float64 `json:"end"`
		Text    string  `json:"text"`
		Speaker string  `json:"speaker"`
	} `json:"segments"`
}

func NewDiarizingTranscriber(opts DiarizingOptions) (*DiarizingTranscriber, error) {
	// Find the diarize.py script
	scriptPaths := []string{
		"scripts/diarize.py",
		filepath.Join(filepath.Dir(os.Args[0]), "..", "scripts", "diarize.py"),
	}

	// Also check relative to the binary location
	if execPath, err := os.Executable(); err == nil {
		scriptPaths = append(scriptPaths,
			filepath.Join(filepath.Dir(execPath), "scripts", "diarize.py"),
			filepath.Join(filepath.Dir(execPath), "..", "scripts", "diarize.py"),
		)
	}

	var scriptPath string
	for _, sp := range scriptPaths {
		if _, err := os.Stat(sp); err == nil {
			scriptPath = sp
			break
		}
	}

	if scriptPath == "" {
		return nil, errors.New("diarize.py script not found")
	}

	// Verify uv is available
	if _, err := exec.LookPath("uv"); err != nil {
		return nil, errors.New("uv not found in PATH (required for running diarize.py)")
	}

	// Set defaults
	if opts.Model == "" {
		opts.Model = "base.en"
	}
	if opts.Device == "" {
		opts.Device = "cpu"
	}

	return &DiarizingTranscriber{
		scriptPath:  scriptPath,
		model:       opts.Model,
		device:      opts.Device,
		hfToken:     opts.HFToken,
		minSpeakers: opts.MinSpeakers,
		maxSpeakers: opts.MaxSpeakers,
	}, nil
}

func (t *DiarizingTranscriber) Close() error {
	return nil
}

func (t *DiarizingTranscriber) Transcribe(audioPath, streamName string) (*Transcript, error) {
	// Parse timestamp from filename
	basename := filepath.Base(audioPath)
	_, tsStr, err := ParseChunkFilename(basename)
	if err != nil {
		tsStr = time.Now().Format("2006-01-02-15-04-05")
	}
	startTime, _ := time.Parse("2006-01-02-15-04-05", tsStr)

	// Build command args
	args := []string{
		"run", "python", t.scriptPath,
		audioPath,
		"--model", t.model,
		"--device", t.device,
	}

	if t.hfToken != "" {
		args = append(args, "--hf-token", t.hfToken)
	}
	if t.minSpeakers > 0 {
		args = append(args, "--min-speakers", fmt.Sprintf("%d", t.minSpeakers))
	}
	if t.maxSpeakers > 0 {
		args = append(args, "--max-speakers", fmt.Sprintf("%d", t.maxSpeakers))
	}

	// Run the diarization script
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("uv", args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("diarization failed: %w: %s", err, stderr.String())
	}

	// Parse JSON output
	var output whisperXOutput
	if err := json.Unmarshal(stdout.Bytes(), &output); err != nil {
		return nil, fmt.Errorf("parsing diarization output: %w", err)
	}

	// Convert to Transcript
	transcript := &Transcript{
		StreamName: streamName,
		ChunkPath:  audioPath,
		StartTime:  startTime,
	}

	var textParts []string
	for _, seg := range output.Segments {
		transcript.Segments = append(transcript.Segments, Segment{
			Start:   time.Duration(seg.Start * float64(time.Second)),
			End:     time.Duration(seg.End * float64(time.Second)),
			Text:    seg.Text,
			Speaker: seg.Speaker,
		})
		if seg.Speaker != "" {
			textParts = append(textParts, fmt.Sprintf("[%s] %s", seg.Speaker, seg.Text))
		} else {
			textParts = append(textParts, seg.Text)
		}
	}

	// Join all text with speaker labels
	for i, part := range textParts {
		if i > 0 {
			transcript.Text += " "
		}
		transcript.Text += part
	}

	return transcript, nil
}

func (t *DiarizingTranscriber) ModelPath() string {
	return t.model
}
