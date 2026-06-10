# ADR 0002: Streaming-First Processing

## Status

Accepted

## Context

trace-replay must process millions of interactions with bounded memory. Loading entire datasets into memory is unacceptable for production workloads.

## Decision

- Importers return `<-chan Interaction` and stream records from `io.Reader`.
- The transform pipeline processes interactions one at a time through middleware.
- The replay scheduler uses bounded worker pools and rate limiters.
- No component loads full files into memory except where the source format requires it (e.g., HAR JSON is parsed once but entries are streamed).

## Consequences

- Memory usage remains predictable under load.
- Backpressure can be applied at each pipeline stage.
- Some formats (HAR) require full parse before streaming entries; this is documented per importer.
