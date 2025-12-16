// ABOUTME: Types for transcription results.
// ABOUTME: Transcript contains timestamped text segments.

package transcribe

import "time"

// TranscriberInterface defines the contract for transcription implementations.
// Both whisper.cpp and whisperX diarizing transcribers implement this.
type TranscriberInterface interface {
	Transcribe(audioPath, streamName string) (*Transcript, error)
	Close() error
}

type Transcript struct {
	StreamName string
	ChunkPath  string
	StartTime  time.Time
	Segments   []Segment
	Text       string
}

type Segment struct {
	Start   time.Duration
	End     time.Duration
	Text    string
	Speaker string // Speaker label from diarization (e.g., "SPEAKER_00")
}
