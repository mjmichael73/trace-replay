# ADR 0001: Interaction-Centric Design

## Status

Accepted

## Context

trace-replay must support multiple protocols (HTTP, GraphQL, gRPC, Kafka, WebSocket, etc.) without redesigning the core architecture for each new protocol.

## Decision

All data flows through a canonical **Interaction** model. Importers convert external formats into interactions; protocol adapters convert interactions into protocol-specific replay actions. The replay scheduler never contains protocol-specific logic.

## Consequences

- New protocols require only a new importer (for capture/import) and adapter (for replay).
- Core components remain stable as protocol support expands.
- Some protocol-specific detail is stored in metadata or payload attributes rather than typed fields.
