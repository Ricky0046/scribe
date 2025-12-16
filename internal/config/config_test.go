// ABOUTME: Tests for configuration loading and validation.
// ABOUTME: Covers valid configs, missing fields, and invalid YAML.

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig_ValidConfig(t *testing.T) {
	content := `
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
`
	path := writeTestConfig(t, content)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(cfg.Streams) != 2 {
		t.Errorf("expected 2 streams, got %d", len(cfg.Streams))
	}
	if cfg.Streams[0].Name != "front-door" {
		t.Errorf("expected stream name 'front-door', got %q", cfg.Streams[0].Name)
	}
	if cfg.ChunkSeconds != 30 {
		t.Errorf("expected chunk_seconds 30, got %d", cfg.ChunkSeconds)
	}
	if cfg.Model != "models/ggml-base.en.bin" {
		t.Errorf("expected model path, got %q", cfg.Model)
	}
	if len(cfg.Outputs) != 2 {
		t.Errorf("expected 2 outputs, got %d", len(cfg.Outputs))
	}
}

func TestLoadConfig_MissingStreams(t *testing.T) {
	content := `
chunk_seconds: 30
model: models/ggml-base.en.bin
`
	path := writeTestConfig(t, content)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for missing streams")
	}
}

func TestLoadConfig_InvalidYAML(t *testing.T) {
	content := `
streams: [
  invalid yaml here
`
	path := writeTestConfig(t, content)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestLoadConfig_DefaultChunkSeconds(t *testing.T) {
	content := `
streams:
  - name: test
    url: rtsp://localhost/stream
model: models/test.bin
outputs:
  - type: stdout
`
	path := writeTestConfig(t, content)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ChunkSeconds != 30 {
		t.Errorf("expected default chunk_seconds 30, got %d", cfg.ChunkSeconds)
	}
}

func writeTestConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}
	return path
}
