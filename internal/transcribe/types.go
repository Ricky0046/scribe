// ABOUTME: Types for transcription results.
// ABOUTME: Transcript contains timestamped text segments.

package transcribe

import "time"

type Transcript struct {
	StreamName string
	ChunkPath  string
	StartTime  time.Time
	Segments   []Segment
	Text       string
}

type Segment struct {
	Start time.Duration
	End   time.Duration
	Text  string
}
