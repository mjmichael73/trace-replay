# trace-replay

trace-replay is a protocol-agnostic interaction engineering platform for capture, import, transformation, replay, and analysis.

It is not a load-testing tool or a log parser — it is an **Interaction Engineering Platform** where replay is one capability among capture, transform, analyze, and compare.

## Workflow

```
Capture / Import → Interaction Model → Transform → Replay → Analyze → Compare
```

## Features

- **Canonical interaction model** — protocol-neutral `Interaction` type for HTTP, GraphQL, gRPC, Kafka, WebSocket, and more
- **Streaming importers** — NDJSON (native) and HAR (HTTP + GraphQL) with memory-bounded processing
- **Protocol adapters** — HTTP and GraphQL replay with host rewriting and header transforms
- **Transform pipeline** — composable middleware for endpoint rewrite, headers, and JSON payload mutation
- **Replay engine** — filtering, concurrency control, rate limiting, and protocol dispatch
- **Observability** — OpenTelemetry tracing and Prometheus metrics

## Quick Start

```bash
# Build
go build -o trace-replay ./cmd/trace-replay

# Import interactions from NDJSON
trace-replay import ndjson interactions.ndjson > output.ndjson

# Import from HAR
trace-replay import har session.har > output.ndjson

# Validate interaction file
trace-replay validate interactions.ndjson

# Replay against a target
trace-replay replay \
  --input interactions.ndjson \
  --target https://staging.example.com \
  --concurrency 8

# Replay with transforms
trace-replay replay \
  --input interactions.ndjson \
  --target https://staging.example.com \
  --transform examples/transform.yaml

# Filter replay
trace-replay replay \
  --input interactions.ndjson \
  --target https://staging.example.com \
  --protocol http \
  --service api.example.com \
  --operation "GET /users" \
  --tag tenant=abc
```

## Architecture

```
Importers → Interaction Stream → Transform Pipeline → Replay Scheduler → Protocol Adapter → Target
```

Core components do not depend on protocol implementations. See [ADRs](docs/adr/) for design decisions.

## Supported Protocols (MVP)

| Capability | HTTP | GraphQL |
|------------|------|---------|
| Import (HAR) | ✓ | ✓ |
| Replay | ✓ | ✓ |

## Transform Configuration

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

## Observability Metrics

| Metric | Description |
|--------|-------------|
| `trace_replay.replay.total` | Total replay attempts |
| `trace_replay.replay.success` | Successful replays |
| `trace_replay.replay.failed` | Failed replays |
| `trace_replay.replay.latency_ms` | Replay latency |
| `trace_replay.import.total` | Imported interactions |
| `trace_replay.pipeline.active` | Active pipeline operations |

## Development

```bash
go test -race ./...
go test -bench=. ./internal/...
```

See [Developer Guide](docs/DEVELOPER.md) for extending importers and adapters.

## License

Apache 2.0
