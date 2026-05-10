# Traffic

Traffic is a protocol-agnostic interaction engineering platform for capture, import, transformation, replay, and analysis.

## Workflow

```
Capture / Import → Interaction Model → Transform → Replay → Analyze → Compare
```

## Quick Start

```bash
# Import interactions from NDJSON
traffic import ndjson interactions.ndjson

# Import from HAR
traffic import har session.har

# Replay against a target
traffic replay --input interactions.ndjson --target https://staging.example.com

# Validate interaction file
traffic validate interactions.ndjson
```

## Documentation

- [Architecture Decision Records](docs/adr/)
- [Developer Guide](docs/DEVELOPER.md)

## License

Apache 2.0
