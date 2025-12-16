// ABOUTME: SQLite output handler for transcripts.
// ABOUTME: Stores transcripts in searchable database with timestamps.

package output

import (
	"database/sql"
	"fmt"

	"github.com/2389/scribe/internal/transcribe"
	_ "modernc.org/sqlite"
)

type SQLiteWriter struct {
	db *sql.DB
}

func NewSQLiteWriter(dbPath string) (*SQLiteWriter, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	// SQLite doesn't handle concurrent writes well, serialize access
	db.SetMaxOpenConns(1)

	if err := createSchema(db); err != nil {
		db.Close()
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
	`
	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("creating schema: %w", err)
	}
	return nil
}

func (w *SQLiteWriter) Write(t *transcribe.Transcript) error {
	_, err := w.db.Exec(
		`INSERT INTO transcripts (stream_name, chunk_path, start_time, text) VALUES (?, ?, ?, ?)`,
		t.StreamName,
		t.ChunkPath,
		t.StartTime,
		t.Text,
	)
	if err != nil {
		return fmt.Errorf("inserting transcript: %w", err)
	}
	return nil
}

func (w *SQLiteWriter) Close() error {
	return w.db.Close()
}
