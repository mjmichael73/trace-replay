# Developer Guide

## Architecture

Traffic processes interactions through a streaming pipeline:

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
| `internal/cli` | CLI commands |

## Building

```bash
go build -o traffic ./cmd/traffic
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

Traffic exposes OpenTelemetry metrics:

- `traffic.replay.total`
- `traffic.replay.success`
- `traffic.replay.failed`
- `traffic.replay.latency_ms`
- `traffic.import.total`
- `traffic.pipeline.active`

Prometheus export is initialized via `observability.Init()`.

## Performance Guidelines

- Importers must stream; avoid loading full datasets except where the format requires it (HAR).
- Use bounded concurrency via `--concurrency`.
- Apply rate limits via `--rate` for controlled replay.
