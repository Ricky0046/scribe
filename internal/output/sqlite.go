// ABOUTME: SQLite output handler for transcripts.
// ABOUTME: Stores transcripts in searchable database with timestamps.

package output

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/2389/scribe/internal/transcribe"
	_ "modernc.org/sqlite"
)

type SQLiteWriter struct {
	db *sql.DB
}

func NewSQLiteWriter(dbPath string) (*SQLiteWriter, error) {
	// Ensure parent directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("creating database directory: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	// SQLite doesn't handle concurrent writes well, serialize access
	db.SetMaxOpenConns(1)

	if err := createSchema(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	return &SQLiteWriter{db: db}, nil
}

func createSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS transcripts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		stream_name TEXT NOT NULL,
		chunk_path TEXT,
		start_time DATETIME NOT NULL,
		text TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_stream_time ON transcripts(stream_name, start_time);

	CREATE TABLE IF NOT EXISTS segments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		transcript_id INTEGER NOT NULL,
		start_offset_ms INTEGER NOT NULL,
		end_offset_ms INTEGER NOT NULL,
		speaker TEXT,
		text TEXT NOT NULL,
		FOREIGN KEY (transcript_id) REFERENCES transcripts(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_segment_transcript ON segments(transcript_id);
	CREATE INDEX IF NOT EXISTS idx_segment_speaker ON segments(speaker);
	`
	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("creating schema: %w", err)
	}
	return nil
}

func (w *SQLiteWriter) Write(t *transcribe.Transcript) error {
	// Insert main transcript
	result, err := w.db.Exec(
		`INSERT INTO transcripts (stream_name, chunk_path, start_time, text) VALUES (?, ?, ?, ?)`,
		t.StreamName,
		t.ChunkPath,
		t.StartTime,
		t.Text,
	)
	if err != nil {
		return fmt.Errorf("inserting transcript: %w", err)
	}

	// Insert segments if present (from diarization)
	if len(t.Segments) > 0 {
		transcriptID, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("getting transcript id: %w", err)
		}

		for _, seg := range t.Segments {
			_, err := w.db.Exec(
				`INSERT INTO segments (transcript_id, start_offset_ms, end_offset_ms, speaker, text) VALUES (?, ?, ?, ?, ?)`,
				transcriptID,
				seg.Start.Milliseconds(),
				seg.End.Milliseconds(),
				seg.Speaker,
				seg.Text,
			)
			if err != nil {
				return fmt.Errorf("inserting segment: %w", err)
			}
		}
	}

	return nil
}

func (w *SQLiteWriter) Close() error {
	return w.db.Close()
}
