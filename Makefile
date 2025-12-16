# ABOUTME: Build and development tasks for scribe.
# ABOUTME: Run 'make help' to see available targets.

.PHONY: build build-all clean run test install-deps download-models help

# Default target
all: build-all

# Build main scribe binary
build:
	go build -o scribe ./cmd/scribe

# Build all binaries
build-all: build
	go build -o scribe-timeline ./cmd/scribe-timeline

# Clean build artifacts
clean:
	rm -f scribe scribe-timeline
	rm -rf data/audio/*

# Run scribe with default config
run: build
	./scribe -config config.yaml -data ./data

# Run tests
test:
	go test ./...

# Install Python dependencies for diarization
install-deps:
	uv sync

# Download whisper models
download-models: models
	@echo "Downloading whisper base.en model..."
	curl -L -o models/ggml-base.en.bin \
		https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.en.bin
	@echo "Done. For better accuracy, also download small.en or medium.en:"
	@echo "  make download-model-small"
	@echo "  make download-model-medium"

download-model-small: models
	curl -L -o models/ggml-small.en.bin \
		https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small.en.bin

download-model-medium: models
	curl -L -o models/ggml-medium.en.bin \
		https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-medium.en.bin

download-rnnoise: models
	@echo "Downloading RNNoise model..."
	curl -L -o models/rnnoise-model.rnnn \
		https://github.com/xiph/rnnoise/raw/master/model.rnnn || \
	curl -L -o models/rnnoise-model.rnnn \
		https://raw.githubusercontent.com/xiph/rnnoise/master/src/rnnoise_data.c && \
		echo "Note: RNNoise model may need manual setup"

# Create models directory
models:
	mkdir -p models

# Create data directories
data-dirs:
	mkdir -p data/audio data/transcripts

# Setup everything for first run
setup: models data-dirs download-models install-deps build-all
	@echo ""
	@echo "Setup complete! Next steps:"
	@echo "  1. Copy config.example.yaml to config.yaml"
	@echo "  2. Edit config.yaml with your RTSP stream URLs"
	@echo "  3. Run: make run"

# Query timeline (last hour)
timeline:
	./scribe-timeline -since 1h

# Query timeline (today)
timeline-today:
	./scribe-timeline -since "00:00"

# Show database stats
db-stats:
	@echo "=== Transcript counts by stream ==="
	@sqlite3 data/scribe.db "SELECT stream_name, COUNT(*) as count FROM transcripts GROUP BY stream_name;"
	@echo ""
	@echo "=== Total transcripts ==="
	@sqlite3 data/scribe.db "SELECT COUNT(*) FROM transcripts;"
	@echo ""
	@echo "=== Segments with speakers ==="
	@sqlite3 data/scribe.db "SELECT speaker, COUNT(*) as count FROM segments WHERE speaker != '' GROUP BY speaker;" 2>/dev/null || echo "(no segments yet)"

# Help
help:
	@echo "Scribe - RTSP Audio Transcription"
	@echo ""
	@echo "Build:"
	@echo "  make build        Build scribe binary"
	@echo "  make build-all    Build all binaries (scribe + scribe-timeline)"
	@echo "  make clean        Remove build artifacts"
	@echo ""
	@echo "Run:"
	@echo "  make run          Run scribe with config.yaml"
	@echo "  make timeline     Show last hour of transcripts"
	@echo "  make timeline-today  Show today's transcripts"
	@echo "  make db-stats     Show database statistics"
	@echo ""
	@echo "Setup:"
	@echo "  make setup        Full setup (models, deps, build)"
	@echo "  make install-deps Install Python deps for diarization"
	@echo "  make download-models  Download whisper base.en model"
	@echo "  make download-model-small   Download small.en (better accuracy)"
	@echo "  make download-model-medium  Download medium.en (best accuracy)"
	@echo ""
	@echo "Test:"
	@echo "  make test         Run Go tests"
