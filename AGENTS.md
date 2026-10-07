# AGENTS.md

## Objective

Build `llmbench`, a Linux command line application in Go. `llmbench` benchmarks one prompt against one or more Ollama models and writes one JSON document to stdout.

## End state

`go build ./...` and `go test ./...` pass clean. The binary reads one prompt from stdin until EOF. It invokes each named model concurrently and writes one JSON array to stdout. Each array element holds one model's result. All errors go to stderr.

## Interface

Model names come from non-flag arguments. The prompt comes from stdin until EOF. Missing models or an empty prompt exit 2. Duplicate model names exit 4 before any request starts.

Declare flags:

- `-n`, `--number`: concurrent request limit. Default 3.
- `--timeoutseconds`: per request timeout in seconds. Default 600.
- `--help`: write usage and exit codes 0, 1, 2, 3, and 4, then exit 0.

Read environment: `OLLAMA_BASE` sets the Ollama base URL. Default `http://127.0.0.1:11434`.

## Wire protocol

Invoke `POST {OLLAMA_BASE}/api/generate` with streaming enabled. Decode the newline delimited JSON stream. Accumulate `response` fields into the model output. Mine the final stream object for stats.

## Per-model object

Each JSON array element holds these keys: `model`, `output`, `error`, `stats`.

`output` holds the accumulated response text, empty or truncated on error. `error` holds an empty string on success or a message string on failure. Omit `stats` when an error precedes the stats.

`stats` holds `total_duration_ms`, `load_duration_ms`, `prompt_eval_count`, `prompt_eval_cached_count`, `prompt_eval_duration_ms`, `eval_count`, `eval_duration_ms`, `tokens_per_second`. Omit any stat the final stream object omits. Exclude `done`, `response`, and `context`.

Convert every Ollama nanosecond duration to milliseconds. Round up to the nearest integer and append the `_ms` suffix. Compute `tokens_per_second` as `eval_count / eval_duration * 1e9` from raw nanoseconds before conversion.

## Concurrency and ordering

Limit concurrent requests with `-n`. The JSON array preserves the model argument order regardless of completion order. Continue executing after a per-model error.

## Exit codes

- 0: every model succeeded.
- 1: one or more models failed with non-timeout errors.
- 2: no model arguments or empty prompt on stdin.
- 3: one or more models timed out and no other error occurred.
- 4: duplicate model names.

## Repository rules

Declare module path `llmbench` in `go.mod`, a bare local name, never fetched remotely. Target Go 1.24 with stdlib only. Both internal files declare `package internal`.

- `cmd/llmbench/main.go`: entry point, flag parsing, usage, exit code selection.
- `internal/ollama.go`: HTTP client, stream decoding, stats conversion.
- `internal/bench.go`: request scheduling, stdin and stdout processing, result assembly.

Write the actual output only to stdout. Write errors to stderr. Follow Linux standards.
