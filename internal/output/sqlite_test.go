// ABOUTME: Tests for SQLite output handler.
// ABOUTME: Verifies transcripts are stored in database correctly.

package output

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/2389/scribe/internal/transcribe"
	_ "modernc.org/sqlite"
)

func TestSQLiteWriter_Write(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")

	w, err := NewSQLiteWriter(dbPath)
	if err != nil {
		t.Fatalf("failed to create writer: %v", err)
	}
	defer w.Close()

	transcript := &transcribe.Transcript{
		StreamName: "front-door",
		ChunkPath:  "/tmp/front-door-2024-12-16-10-30-00.wav",
		StartTime:  time.Date(2024, 12, 16, 10, 30, 0, 0, time.UTC),
		Text:       "Hello from the front door.",
	}

	if err := w.Write(transcript); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	// Verify data in database
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM transcripts").Scan(&count)
	if err != nil {
		t.Fatalf("failed to query: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 row, got %d", count)
	}

	var text, stream string
	err = db.QueryRow("SELECT stream_name, text FROM transcripts").Scan(&stream, &text)
	if err != nil {
		t.Fatalf("failed to query row: %v", err)
	}
	if stream != "front-door" {
		t.Errorf("expected stream 'front-door', got %q", stream)
	}
	if text != "Hello from the front door." {
		t.Errorf("expected text, got %q", text)
	}
}

func TestSQLiteWriter_MultipleWrites(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")

	w, err := NewSQLiteWriter(dbPath)
	if err != nil {
		t.Fatalf("failed to create writer: %v", err)
	}
	defer w.Close()

	for i := 0; i < 5; i++ {
		transcript := &transcribe.Transcript{
			StreamName: "test",
			StartTime:  time.Now().Add(time.Duration(i) * time.Minute),
			Text:       "Test message",
		}
		if err := w.Write(transcript); err != nil {
			t.Fatalf("write %d failed: %v", i, err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	var count int
	db.QueryRow("SELECT COUNT(*) FROM transcripts").Scan(&count)
	if count != 5 {
		t.Errorf("expected 5 rows, got %d", count)
	}
}
