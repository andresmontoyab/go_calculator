# Calculator Backend

A Go backend for a calculator service, structured with Clean Architecture.

## Quick Start

```bash
# Run the API server
go run ./cmd/api

# Run all unit tests
go test ./...

# Run integration tests (requires build tag)
go test -tags integration ./tests/integration/...
```

## Project Structure

```
backend/
├── cmd/
│   └── api/
│       └── main.go          # Composition root — wires all layers together
├── domain/                  # Business rules, zero external deps
├── application/             # Use cases, port interfaces
├── adapters/                # HTTP handlers, DB implementations
│   ├── http/
│   └── db/
├── tests/
│   └── integration/         # Cross-layer integration tests
├── internal/
│   └── shared/              # Shared error types, config structs
├── architecture.md          # Dependency rules, golden path
└── README.md
```

## Architecture Summary

The project follows Clean Architecture with three code layers and a dedicated test layer:

| Layer | Responsibility |
|---|---|
| `domain/` | Pure business logic — operations, validation, domain errors |
| `application/` | Use cases — orchestrates domain and external ports |
| `adapters/` | I/O — HTTP handlers, DB repositories, message consumers |
| `tests/` | Integration tests that span multiple layers |

Dependency direction: `adapters → application → domain`. Nothing ever points outward.

See [`architecture.md`](./architecture.md) for the full architecture contract.

## Running Tests

```bash
# Unit tests (fast, no external deps)
go test ./...

# With race detector
go test -race ./...

# Integration tests only
go test -tags integration ./tests/integration/...

# Specific package
go test ./domain/...
```

## Adding a New Operation

See the end-to-end golden path in [`architecture.md`](./architecture.md#end-to-end-golden-path-add-modulo-operation).
