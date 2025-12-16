#!/bin/bash
# ABOUTME: Starts a local RTSP server for testing.
# ABOUTME: Uses ffmpeg to stream a test file over RTSP.

set -e

PORT=${1:-8554}
INPUT=${2:-testdata/sample.wav}

echo "Starting RTSP server on port $PORT with $INPUT"
echo "Stream URL: rtsp://localhost:$PORT/test"

# Loop the input file as an RTSP stream
ffmpeg -re -stream_loop -1 \
    -i "$INPUT" \
    -c:a pcm_s16le -ar 16000 -ac 1 \
    -f rtsp \
    "rtsp://localhost:$PORT/test"
