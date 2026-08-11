# listnr

A small speech-to-text CLI. It calls [OpenAI's transcription API](https://platform.openai.com/docs/guides/speech-to-text)
and prints a clean, stable text/JSON contract, so other services (a dyboard
automation, for example) can shell out to it without caring which engine
sits underneath.

Audio is sent to the OpenAI API for transcription — this is not a fully
local/offline tool. You'll need an OpenAI API key.

## Prerequisites

- Go 1.22+ (to build)
- An OpenAI API key with access to the transcription endpoint

## Install

```sh
go install github.com/dyl0115/listnr/cmd/listnr@latest
```

Or build locally:

```sh
go build -o bin/listnr ./cmd/listnr
```

## Usage

```sh
# plain text to stdout
listnr recording.m4a --api-key sk-...

# text + timestamped segments, as JSON
listnr recording.m4a --api-key sk-... --json
```

API key, model, and language can also be set via environment variables so
you don't have to pass flags every call:

```sh
export OPENAI_API_KEY=sk-...
export LISTNR_OPENAI_MODEL=whisper-1  # default: whisper-1
export LISTNR_LANGUAGE=ko             # default: ko

listnr recording.m4a
```

### `--json` output shape

```json
{
  "text": "안녕하세요 반갑습니다",
  "language": "ko",
  "duration": 2.48,
  "segments": [
    { "start": 0.0, "end": 2.48, "text": "안녕하세요 반갑습니다" }
  ]
}
```

This is the contract downstream tools should rely on — it stays the same
even if the engine backing `internal/openai` ever changes. Note that
timestamped segments require a model that supports `verbose_json`
(`whisper-1` does); other OpenAI transcription models may only fill in
`text`.

## Why a CLI instead of a server

listnr is meant to be invoked as a subprocess by whatever needs a
transcript (a dyboard backend route that receives uploaded audio, a
script, a cron job) rather than running as its own long-lived service.
Keeps it simple, reusable, and easy to swap out — and keeps the OpenAI
API key in one place instead of every caller needing its own.
