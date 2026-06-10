# Developer Guide

## Architecture

trace-replay processes interactions through a streaming pipeline:

```
Importers → Interaction Stream → Transform Pipeline → Replay Scheduler → Protocol Adapter
```

Core packages:

| Package | Purpose |
|---------|---------|
| `pkg/interaction` | Canonical interaction model and NDJSON streaming |
| `internal/importer` | Pluggable importers (NDJSON, HAR) |
| `internal/adapter` | Protocol adapters (HTTP, GraphQL) |
| `internal/transform` | Composable transformation middleware |
| `internal/replay` | Filtering, scheduling, and engine orchestration |
| `internal/observability` | OpenTelemetry tracing and Prometheus metrics |
| `internal/cli` | `trace-replay` CLI commands |

## CLI

The binary and root command name is `trace-replay` (see `internal/cli/name.go`).

```bash
trace-replay import <importer> <file>
trace-replay replay --input <file> --target <url> [flags]
trace-replay validate <file>
trace-replay version
```

## Building

```bash
go build -o trace-replay ./cmd/trace-replay
```

## Running Tests

```bash
go test -race ./...
go test -bench=. ./internal/...
```

## Adding an Importer

1. Implement `importer.Importer` in `internal/importer/`.
2. Register in `DefaultRegistry()`.
3. Add tests and documentation.

## Adding a Protocol Adapter

1. Implement `adapter.ProtocolAdapter` in `internal/adapter/`.
2. Register in the replay CLI or custom engine setup.
3. Add adapter tests with `httptest`.

## Transform Configuration

Example YAML (`transform.yaml`):

```yaml
rewrite:
  endpoint:
    from: prod.company.com
    to: staging.company.com
headers:
  remove:
    - Authorization
  add:
    X-Test: "true"
replace:
  - path: $.customer.email
    value: test@example.com
```

## Observability

trace-replay exposes OpenTelemetry metrics:

- `trace_replay.replay.total`
- `trace_replay.replay.success`
- `trace_replay.replay.failed`
- `trace_replay.replay.latency_ms`
- `trace_replay.import.total`
- `trace_replay.pipeline.active`

Prometheus export is initialized via `observability.Init()`.

## Performance Guidelines

- Importers must stream; avoid loading full datasets except where the format requires it (HAR).
- Use bounded concurrency via `--concurrency`.
- Apply rate limits via `--rate` for controlled replay.

## Releasing

Cross-platform binaries are built via `scripts/build-release.sh` for:

- Linux (`amd64`, `arm64`)
- macOS (`amd64`, `arm64`)
- Windows (`amd64`, `arm64`)

Local release build:

```bash
make release-build VERSION=v0.1.0
```

Publishing to GitHub Releases (push a version tag):

```bash
git tag v0.1.0
git push origin v0.1.0
```

The [release workflow](.github/workflows/release.yml) builds archives, checksums, and uploads assets to the GitHub Release for that tag.
