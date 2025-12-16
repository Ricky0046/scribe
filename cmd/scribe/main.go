// ABOUTME: Entry point for scribe - RTSP audio transcription service.
// ABOUTME: Loads config, initializes pipelines, handles graceful shutdown.

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/2389/scribe/internal/config"
	"github.com/2389/scribe/internal/output"
	"github.com/2389/scribe/internal/pipeline"
	"github.com/2389/scribe/internal/transcribe"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "config.yaml", "path to config file")
	dataDir := flag.String("data", "data", "path to data directory")
	flag.Parse()

	// Load config
	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	log.Printf("loaded config: %d streams, %d outputs", len(cfg.Streams), len(cfg.Outputs))

	// Initialize transcriber
	tr, err := transcribe.New(cfg.Model)
	if err != nil {
		return fmt.Errorf("initializing transcriber: %w", err)
	}
	defer tr.Close()

	// Initialize outputs
	outputs, err := initOutputs(cfg.Outputs, *dataDir)
	if err != nil {
		return fmt.Errorf("initializing outputs: %w", err)
	}
	defer closeOutputs(outputs)

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Printf("received signal %v, shutting down...", sig)
		cancel()
	}()

	// Start pipelines
	var wg sync.WaitGroup
	for _, stream := range cfg.Streams {
		wg.Add(1)
		go func(s config.Stream) {
			defer wg.Done()
			p := &pipeline.Pipeline{
				Stream:       s,
				ChunkDir:     filepath.Join(*dataDir, "audio"),
				ChunkSeconds: cfg.ChunkSeconds,
				Transcriber:  tr,
				Outputs:      outputs,
			}
			log.Printf("[%s] starting pipeline", s.Name)
			if err := p.Run(ctx); err != nil && err != context.Canceled {
				log.Printf("[%s] pipeline error: %v", s.Name, err)
			}
			log.Printf("[%s] pipeline stopped", s.Name)
		}(stream)
	}

	log.Printf("scribe running with %d streams", len(cfg.Streams))
	wg.Wait()
	log.Println("scribe stopped")

	return nil
}

func initOutputs(cfgOutputs []config.Output, dataDir string) ([]output.Writer, error) {
	var outputs []output.Writer

	for _, o := range cfgOutputs {
		switch o.Type {
		case "file":
			path := o.Path
			if path == "" {
				path = filepath.Join(dataDir, "transcripts")
			}
			w, err := output.NewFileWriter(path)
			if err != nil {
				return nil, err
			}
			outputs = append(outputs, w)

		case "sqlite":
			path := o.Path
			if path == "" {
				path = filepath.Join(dataDir, "scribe.db")
			}
			w, err := output.NewSQLiteWriter(path)
			if err != nil {
				return nil, err
			}
			outputs = append(outputs, w)

		case "stdout":
			outputs = append(outputs, output.NewStdoutWriter(nil))

		default:
			return nil, fmt.Errorf("unknown output type: %s", o.Type)
		}
	}

	return outputs, nil
}

func closeOutputs(outputs []output.Writer) {
	for _, o := range outputs {
		o.Close()
	}
}
