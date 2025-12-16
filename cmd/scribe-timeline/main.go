// ABOUTME: CLI tool to query and display merged transcript timeline.
// ABOUTME: Interleaves transcripts from all streams by timestamp with optional deduplication.

package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Transcript struct {
	ID         int
	StreamName string
	StartTime  time.Time
	Text       string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	dbPath := flag.String("db", "data/scribe.db", "path to SQLite database")
	since := flag.String("since", "", "start time (e.g., '2024-12-16 10:00:00' or '1h' for last hour)")
	until := flag.String("until", "", "end time (e.g., '2024-12-16 12:00:00')")
	stream := flag.String("stream", "", "filter by stream name (comma-separated for multiple)")
	dedup := flag.Bool("dedup", true, "deduplicate similar phrases across streams within 5s window")
	limit := flag.Int("limit", 100, "maximum number of results")
	flag.Parse()

	db, err := sql.Open("sqlite", *dbPath)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer func() { _ = db.Close() }()

	// Build query
	query := `SELECT id, stream_name, start_time, text FROM transcripts WHERE 1=1`
	var args []interface{}

	// Parse time filters
	if *since != "" {
		sinceTime, err := parseTimeArg(*since)
		if err != nil {
			return fmt.Errorf("parsing -since: %w", err)
		}
		query += ` AND start_time >= ?`
		args = append(args, sinceTime)
	}

	if *until != "" {
		untilTime, err := parseTimeArg(*until)
		if err != nil {
			return fmt.Errorf("parsing -until: %w", err)
		}
		query += ` AND start_time <= ?`
		args = append(args, untilTime)
	}

	// Stream filter
	if *stream != "" {
		streams := strings.Split(*stream, ",")
		placeholders := make([]string, len(streams))
		for i, s := range streams {
			placeholders[i] = "?"
			args = append(args, strings.TrimSpace(s))
		}
		query += fmt.Sprintf(` AND stream_name IN (%s)`, strings.Join(placeholders, ","))
	}

	query += ` ORDER BY start_time ASC LIMIT ?`
	args = append(args, *limit)

	rows, err := db.Query(query, args...)
	if err != nil {
		return fmt.Errorf("querying database: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var transcripts []Transcript
	for rows.Next() {
		var t Transcript
		var startTimeStr string
		if err := rows.Scan(&t.ID, &t.StreamName, &startTimeStr, &t.Text); err != nil {
			return fmt.Errorf("scanning row: %w", err)
		}
		t.StartTime, _ = time.Parse("2006-01-02 15:04:05", startTimeStr)
		if t.StartTime.IsZero() {
			t.StartTime, _ = time.Parse(time.RFC3339, startTimeStr)
		}
		transcripts = append(transcripts, t)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterating rows: %w", err)
	}

	if len(transcripts) == 0 {
		fmt.Println("No transcripts found.")
		return nil
	}

	// Deduplicate if enabled
	if *dedup {
		transcripts = deduplicateTranscripts(transcripts)
	}

	// Display results
	fmt.Printf("=== Transcript Timeline (%d entries) ===\n\n", len(transcripts))
	for _, t := range transcripts {
		timestamp := t.StartTime.Format("15:04:05")
		if t.StartTime.Format("2006-01-02") != time.Now().Format("2006-01-02") {
			timestamp = t.StartTime.Format("2006-01-02 15:04:05")
		}
		fmt.Printf("[%s] %-12s %s\n", timestamp, t.StreamName, t.Text)
	}

	return nil
}

func parseTimeArg(arg string) (time.Time, error) {
	// Try relative time (e.g., "1h", "30m", "2h30m")
	if d, err := time.ParseDuration(arg); err == nil {
		return time.Now().Add(-d), nil
	}

	// Try various absolute formats
	formats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"15:04:05",
		"15:04",
		time.RFC3339,
	}

	for _, format := range formats {
		if t, err := time.Parse(format, arg); err == nil {
			// If only time provided, use today's date
			if format == "15:04:05" || format == "15:04" {
				now := time.Now()
				t = time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.Local)
			}
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unrecognized time format: %s", arg)
}

// deduplicateTranscripts removes similar phrases that appear across multiple streams
// within a short time window (indicating the same audio was captured by multiple cameras).
func deduplicateTranscripts(transcripts []Transcript) []Transcript {
	if len(transcripts) == 0 {
		return transcripts
	}

	const windowSeconds = 5
	var result []Transcript
	seen := make(map[string]time.Time) // normalized text -> last seen time

	for _, t := range transcripts {
		normalized := normalizeText(t.Text)
		if normalized == "" {
			continue
		}

		// Check if we've seen similar text recently
		if lastSeen, ok := seen[normalized]; ok {
			if t.StartTime.Sub(lastSeen).Abs() < time.Duration(windowSeconds)*time.Second {
				// Skip duplicate
				continue
			}
		}

		seen[normalized] = t.StartTime
		result = append(result, t)
	}

	return result
}

// normalizeText prepares text for comparison by lowercasing and removing extra whitespace.
func normalizeText(text string) string {
	text = strings.ToLower(text)
	text = strings.Join(strings.Fields(text), " ")
	return strings.TrimSpace(text)
}
