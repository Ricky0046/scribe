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
