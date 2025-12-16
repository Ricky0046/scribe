# ABOUTME: Speaker diarization script using whisperX.
# ABOUTME: Transcribes audio with speaker labels, outputs JSON.

import argparse
import json
import os
import sys

import whisperx


def main():
    parser = argparse.ArgumentParser(description="Transcribe audio with speaker diarization")
    parser.add_argument("audio_file", help="Path to audio file (WAV, 16kHz mono)")
    parser.add_argument("--model", default="base.en", help="Whisper model size (default: base.en)")
    parser.add_argument("--device", default="cpu", help="Device to use (cpu, cuda, mps)")
    parser.add_argument("--hf-token", default=os.environ.get("HF_TOKEN", ""),
                        help="HuggingFace token for pyannote (or set HF_TOKEN env var)")
    parser.add_argument("--min-speakers", type=int, default=None, help="Minimum number of speakers")
    parser.add_argument("--max-speakers", type=int, default=None, help="Maximum number of speakers")
    parser.add_argument("--output", "-o", help="Output JSON file (default: stdout)")
    args = parser.parse_args()

    if not os.path.exists(args.audio_file):
        print(f"Error: Audio file not found: {args.audio_file}", file=sys.stderr)
        sys.exit(1)

    # Detect device
    device = args.device
    if device == "mps":
        import torch
        if not torch.backends.mps.is_available():
            print("MPS not available, falling back to CPU", file=sys.stderr)
            device = "cpu"

    compute_type = "float32" if device == "cpu" else "float16"

    # Load model
    model = whisperx.load_model(args.model, device, compute_type=compute_type)

    # Transcribe
    audio = whisperx.load_audio(args.audio_file)
    result = model.transcribe(audio, batch_size=16)

    # Align whisper output
    model_a, metadata = whisperx.load_align_model(language_code=result["language"], device=device)
    result = whisperx.align(result["segments"], model_a, metadata, audio, device, return_char_alignments=False)

    # Diarize (requires HF token for pyannote)
    if args.hf_token:
        diarize_model = whisperx.DiarizationPipeline(use_auth_token=args.hf_token, device=device)
        diarize_segments = diarize_model(
            audio,
            min_speakers=args.min_speakers,
            max_speakers=args.max_speakers
        )
        result = whisperx.assign_word_speakers(diarize_segments, result)
    else:
        print("Warning: No HF_TOKEN provided, skipping speaker diarization", file=sys.stderr)
        # Add placeholder speaker labels
        for segment in result.get("segments", []):
            segment["speaker"] = "SPEAKER_00"

    # Format output
    output = {
        "language": result.get("language", "en"),
        "segments": []
    }

    for segment in result.get("segments", []):
        output["segments"].append({
            "start": segment.get("start", 0),
            "end": segment.get("end", 0),
            "text": segment.get("text", "").strip(),
            "speaker": segment.get("speaker", "SPEAKER_00"),
        })

    # Output
    json_str = json.dumps(output, indent=2)
    if args.output:
        with open(args.output, "w") as f:
            f.write(json_str)
    else:
        print(json_str)


if __name__ == "__main__":
    main()
