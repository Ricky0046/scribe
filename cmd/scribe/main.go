// ABOUTME: Entry point for scribe - RTSP audio transcription service.
// ABOUTME: Loads config, initializes pipelines, handles graceful shutdown.

package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	fmt.Println("scribe starting...")
	return nil
}
