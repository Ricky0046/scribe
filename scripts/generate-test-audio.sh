#!/bin/bash
# ABOUTME: Generates test audio files for testing.
# ABOUTME: Creates WAV files with speech synthesis.

set -e

mkdir -p testdata

# Generate 30 seconds of speech-like audio (tone for now)
ffmpeg -f lavfi -i "sine=frequency=440:duration=30" \
    -ar 16000 -ac 1 \
    -y testdata/sample.wav

echo "Created testdata/sample.wav"
