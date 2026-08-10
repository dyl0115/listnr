# listnr

A small, local speech-to-text CLI. It wraps [whisper.cpp](https://github.com/ggerganov/whisper.cpp)
and prints a clean, stable text/JSON contract, so other services (a dyboard
automation, for example) can shell out to it without caring which engine
sits underneath.

Audio never leaves the machine listnr runs on — no cloud API, no key to
manage.

## Prerequisites

- Go 1.22+ (to build)
- [whisper.cpp](https://github.com/ggerganov/whisper.cpp) built, with its
  CLI binary (`whisper-cli`, formerly `main`) on your `PATH`
- A whisper GGML model file (e.g. download via whisper.cpp's
  `models/download-ggml-model.sh small`)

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
listnr recording.m4a --model ~/models/ggml-small.bin

# text + timestamped segments, as JSON
listnr recording.m4a --model ~/models/ggml-small.bin --json
```

Model path and language can also be set via environment variables so you
don't have to pass flags every call:

```sh
export LISTNR_MODEL_PATH=~/models/ggml-small.bin
export LISTNR_LANGUAGE=ko          # default: ko
export LISTNR_WHISPER_BIN=whisper-cli  # default: whisper-cli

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
even if the engine backing `internal/whisper` ever changes.

## Why a CLI instead of a server

listnr is meant to be invoked as a subprocess by whatever needs a
transcript (a dyboard backend route that receives uploaded audio, a
script, a cron job) rather than running as its own long-lived service.
Keeps it simple, reusable, and easy to swap out.
