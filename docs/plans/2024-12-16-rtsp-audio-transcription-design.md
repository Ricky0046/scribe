# RTSP Audio Transcription Service (Scribe)

Real-time-ish audio transcription from IP camera RTSP streams using whisper.cpp.

## Requirements

- Capture audio from 2-5 IP camera RTSP streams
- Transcribe using whisper.cpp (Go bindings)
- < 2 minute latency (batch processing in 30-second chunks)
- Runs on local machine with GPU (Mac Metal or CUDA)
- Flexible outputs: text files, SQLite, stdout, webhooks

## Architecture

Three-stage pipeline per stream:

```
┌─────────────┐    ┌──────────────┐    ┌─────────────┐    ┌─────────────┐
│ RTSP Capture│───▶│ Audio Chunker│───▶│ Transcriber │───▶│   Outputs   │
│   (ffmpeg)  │    │  (30s WAV)   │    │(whisper.cpp)│    │(file/db/ws) │
└─────────────┘    └──────────────┘    └─────────────┘    └─────────────┘
```

### Components

1. **RTSP Capture** - ffmpeg subprocess pulls audio, converts to 16kHz mono WAV
2. **Audio Chunker** - Rotates chunks every 30 seconds, manages temp files
3. **Transcriber** - go-whisper bindings to whisper.cpp, processes chunks
4. **Outputs** - Pluggable sinks: file writer, SQLite, stdout, webhook

### Why ffmpeg?

ffmpeg handles RTSP/RTP complexity, codec transcoding, and IP camera edge cases better than pure Go RTSP libraries.

## Data Flow

### Chunk Strategy

- 30-second chunks (fast enough for latency target, long enough for context)
- Rolling buffer via ffmpeg segment muxer
- WAV format: 16kHz mono PCM (whisper.cpp input requirement)
- Auto-cleanup of processed chunks

### Directory Structure

```
scribe/
├── config.yaml           # streams, outputs, settings
├── data/
│   ├── audio/           # temp chunks (auto-cleaned)
│   │   ├── camera-1/
│   │   └── camera-2/
│   ├── transcripts/     # text output by date
│   │   ├── camera-1/
│   │   │   └── 2024-12-16/
│   │   └── camera-2/
│   └── scribe.db        # SQLite (if enabled)
└── models/
    └── ggml-base.en.bin # whisper model
```

### Configuration

```yaml
streams:
  - name: front-door
    url: rtsp://192.168.1.100:554/stream1
  - name: garage
    url: rtsp://192.168.1.101:554/stream1

chunk_seconds: 30
model: models/ggml-base.en.bin

outputs:
  - type: file
  - type: sqlite
  - type: stdout
```

## Package Structure

```
scribe/
├── cmd/
│   └── scribe/
│       └── main.go        # CLI entry, config, pipeline orchestration
├── internal/
│   ├── capture/
│   │   └── rtsp.go        # ffmpeg process management, chunk rotation
│   ├── transcribe/
│   │   └── whisper.go     # go-whisper wrapper, model loading
│   ├── output/
│   │   ├── file.go
│   │   ├── sqlite.go
│   │   └── stdout.go
│   └── pipeline/
│       └── pipeline.go    # orchestrates capture→transcribe→output
├── config.yaml
├── go.mod
└── go.sum
```

## Concurrency Model

```
main goroutine
    │
    ├── Stream 1 Pipeline goroutine
    │       ├── ffmpeg capture (subprocess)
    │       ├── chunk watcher
    │       └── transcribe worker
    │
    ├── Stream 2 Pipeline goroutine
    │       └── ... same pattern
    │
    └── Shared transcribe semaphore (limits concurrent GPU work)
```

- Each stream runs its own pipeline goroutine
- Channels connect stages: `chunks chan string` → `transcripts chan Transcript`
- Graceful shutdown via `context.Context`
- SIGINT stops ffmpeg processes cleanly

## Error Handling & Resilience

### Stream Failures

- Camera offline: exponential backoff retry (1s → 60s max)
- ffmpeg crash: automatic restart with logging
- Network blip: ffmpeg handles short blips; we handle longer outages

### Transcription Failures

- Corrupted chunk: log, skip, continue
- Model OOM: reduce concurrency, retry
- Silence: detect via audio level, optionally skip

### Health Monitoring

```go
type StreamHealth struct {
    Name             string
    Status           string    // "running", "reconnecting", "error"
    LastChunk        time.Time
    ChunksTotal      int64
    TranscriptsTotal int64
    Errors           int64
}
```

- HTTP endpoint at `/health` for monitoring
- Structured JSON logging

### Startup Behavior

- Validate RTSP URLs before starting pipelines
- Pre-load whisper model once, share across streams
- Fail fast on bad config; be resilient at runtime

## Testing Strategy

### Unit Tests

- Config parsing (valid, invalid, missing fields)
- Chunk filename generation and parsing
- Output formatters (transcript → file, → SQL row)

### Integration Tests

- ffmpeg capture with test RTSP stream
- whisper transcription of known audio → expected text
- Full pipeline with local RTSP source

### Test Fixtures

```
testdata/
├── sample-30s.wav       # known audio, known transcript
├── silence-30s.wav      # silence handling
├── config-valid.yaml
└── config-invalid.yaml
```

### Scenario Tests

Real streams, real whisper, no mocks:

- Camera offline mid-chunk → recovery, no data loss
- Network latency spike → chunks queue, transcription catches up
- Whisper slower than chunk interval → backpressure handling
- Simultaneous 5-stream startup → no race conditions
- Graceful shutdown mid-transcription → no orphaned processes
- Disk full → graceful degradation
- Invalid RTSP credentials → fast, clear failure

### E2E Test

- Local RTSP server (ffmpeg)
- Run scribe against it
- Verify transcript files with expected content

## Dependencies

- Go 1.22+
- ffmpeg (system install)
- whisper.cpp + go-whisper bindings
- Whisper model (ggml-base.en.bin or similar)

## Summary

| Aspect | Decision |
|--------|----------|
| RTSP capture | ffmpeg subprocess |
| Audio format | 16kHz mono WAV |
| Chunk size | 30 seconds |
| Transcription | whisper.cpp via go-whisper |
| Concurrency | goroutine per stream |
| Outputs | file, SQLite, stdout (pluggable) |
| Config | Single YAML file |
| Resilience | Auto-retry, health endpoint |
| Testing | TDD + scenario tests, real deps |
