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
