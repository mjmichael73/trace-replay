# ADR 0003: Pluggable Importers and Protocol Adapters

## Status

Accepted

## Context

trace-replay must support many import sources and replay targets without coupling core logic to specific implementations.

## Decision

Define two plugin interfaces:

```go
type Importer interface {
    Name() string
    Import(ctx context.Context, reader io.Reader) (<-chan Interaction, error)
}

type ProtocolAdapter interface {
    Name() string
    Replay(ctx context.Context, interaction Interaction) (ReplayResult, error)
}
```

Registries map names to implementations. CLI and replay engine resolve by name at runtime.

## Consequences

- Third-party importers and adapters can be registered without modifying core packages.
- Protocol dispatch is centralized in the replay scheduler.
