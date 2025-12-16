// ABOUTME: Slack webhook output for transcripts.
// ABOUTME: Posts transcriptions to Slack channel via incoming webhook.

package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/2389/scribe/internal/transcribe"
)

type SlackWriter struct {
	webhookURL string
	channel    string // Optional channel override
	username   string // Bot username
	emoji      string // Bot emoji
	client     *http.Client
	minLength  int // Minimum text length to post (skip noise)
}

type SlackOptions struct {
	WebhookURL string
	Channel    string // Optional: override webhook's default channel
	Username   string // Bot display name (default: "Scribe")
	Emoji      string // Bot emoji (default: ":studio_microphone:")
	MinLength  int    // Min chars to post (default: 10, skips "[Music]" etc)
}

type slackMessage struct {
	Channel   string       `json:"channel,omitempty"`
	Username  string       `json:"username,omitempty"`
	IconEmoji string       `json:"icon_emoji,omitempty"`
	Text      string       `json:"text,omitempty"`
	Blocks    []slackBlock `json:"blocks,omitempty"`
}

type slackBlock struct {
	Type string     `json:"type"`
	Text *slackText `json:"text,omitempty"`
}

type slackText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func NewSlackWriter(opts SlackOptions) (*SlackWriter, error) {
	if opts.WebhookURL == "" {
		return nil, fmt.Errorf("slack webhook URL is required")
	}

	if opts.Username == "" {
		opts.Username = "Scribe"
	}
	if opts.Emoji == "" {
		opts.Emoji = ":studio_microphone:"
	}
	if opts.MinLength == 0 {
		opts.MinLength = 10
	}

	return &SlackWriter{
		webhookURL: opts.WebhookURL,
		channel:    opts.Channel,
		username:   opts.Username,
		emoji:      opts.Emoji,
		client:     &http.Client{Timeout: 10 * time.Second},
		minLength:  opts.MinLength,
	}, nil
}

func (w *SlackWriter) Write(t *transcribe.Transcript) error {
	// Skip short/noise transcriptions
	text := strings.TrimSpace(t.Text)
	if len(text) < w.minLength {
		return nil
	}

	// Skip music/noise-only transcriptions
	if isNoiseOnly(text) {
		return nil
	}

	// Format the message
	msg := w.formatMessage(t)

	// Send to Slack
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshaling slack message: %w", err)
	}

	resp, err := w.client.Post(w.webhookURL, "application/json", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("posting to slack: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("slack returned status %d", resp.StatusCode)
	}

	return nil
}

func (w *SlackWriter) formatMessage(t *transcribe.Transcript) slackMessage {
	var text strings.Builder

	// Simple format: [camera] transcription
	text.WriteString(fmt.Sprintf("*[%s]* ", t.StreamName))

	// If we have segments with speakers, include speaker labels inline
	if len(t.Segments) > 0 && t.Segments[0].Speaker != "" {
		var parts []string
		for _, seg := range t.Segments {
			if seg.Text == "" {
				continue
			}
			speaker := strings.Replace(seg.Speaker, "SPEAKER_", "", 1)
			parts = append(parts, fmt.Sprintf("(%s) %s", speaker, strings.TrimSpace(seg.Text)))
		}
		text.WriteString(strings.Join(parts, " "))
	} else {
		// Plain text
		text.WriteString(t.Text)
	}

	msg := slackMessage{
		Username:  w.username,
		IconEmoji: w.emoji,
		Text:      text.String(),
	}

	if w.channel != "" {
		msg.Channel = w.channel
	}

	return msg
}

func (w *SlackWriter) Close() error {
	return nil
}

// isNoiseOnly checks if the transcription is just noise markers.
func isNoiseOnly(text string) bool {
	lower := strings.ToLower(text)
	noiseMarkers := []string{
		"[music]",
		"(music)",
		"[silence]",
		"(silence)",
		"[noise]",
		"(noise)",
		"[inaudible]",
		"(inaudible)",
		"[applause]",
		"(applause)",
		"♪",
	}

	for _, marker := range noiseMarkers {
		if strings.Contains(lower, marker) && len(text) < 30 {
			return true
		}
	}

	return false
}
