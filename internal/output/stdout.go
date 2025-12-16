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
