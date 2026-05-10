# ADR 0004: Transformation Pipeline as Middleware

## Status

Accepted

## Context

Interactions must be rewritten, anonymized, and mutated before replay. Transformations must be composable and protocol-agnostic where possible.

## Decision

Implement transformations as middleware in a pipeline:

```
Importer → Transform 1 → Transform 2 → … → Replay
```

Each `Transform` accepts and returns an `Interaction`. Configuration is YAML-driven for endpoint rewriting, header manipulation, and JSON path payload mutation.

## Consequences

- Transform order is explicit and configurable.
- Protocol-specific anonymizers can be added as transforms without changing the pipeline structure.
