# Frontend

This is the frontend for the calculator project. It follows a strict layered architecture with unidirectional data flow. See [architecture.md](./architecture.md) for the full specification.

## Structure

```
frontend/
├── views/      # UI components — render only, no logic
├── hooks/      # Lifecycle, API orchestration, data transformation, error handling
├── apis/       # HTTP calls — DTOs in, DTOs out
├── models/     # UI-centric data structures
└── dtos/       # Backend contract data structures
```

## Data flow

```
view → hooks → apis → backend
         ↕
      dto ↔ model
```

Each layer has a `README.md` with its specific rules and patterns.
