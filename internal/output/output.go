// ABOUTME: Output interface for transcription results.
// ABOUTME: Implementations write transcripts to various destinations.

package output

import "github.com/2389/scribe/internal/transcribe"

type Writer interface {
	Write(t *transcribe.Transcript) error
	Close() error
}
