# Frontend Architecture

## Overview

This project is written in **TypeScript**. All files must use `.ts` or `.tsx` extensions. JavaScript files are not allowed. Every value, parameter, return type, and data structure must be explicitly typed — `any` is forbidden.

This project follows a strict **unidirectional data flow** with clearly separated layers. Each layer has a single, well-defined responsibility. AI tools generating code for this project must respect these boundaries — violating them is never acceptable, even for convenience.

```
view → hooks → apis → backend
         ↕
      dto ↔ model
```

---

## Layers

### `views/`
**Responsibility:** Render UI and react to user interactions.

- Receives data exclusively from hooks.
- Triggers hook functions in response to user events (clicks, form submissions, etc.).
- Decides what to render based on the state exposed by hooks — including `loading` and `error` states.
- Never imports from `apis/`.
- Never transforms data or contains business logic.
- Never catches errors — error handling belongs to the hook.

### `hooks/`
**Responsibility:** Lifecycle management, API orchestration, and data transformation.

- Calls the `apis/` layer to fetch or send data.
- Transforms DTOs into models (and models into DTOs for write operations).
- Owns all error handling from the `apis/` layer — never lets a raw error reach the view.
- Exposes a structured state to the view: `{ data: Model | null, loading: boolean, error: string | null }`.
- Never returns raw backend data (DTOs) to the view.

### `apis/`
**Responsibility:** Execute HTTP calls to the backend.

- The only layer allowed to communicate with external services.
- Receives and returns DTOs.
- Does not transform data, manage state, or contain business logic.
- Surfaces HTTP-level errors (network failures, non-2xx status codes) to the hooks layer.

### `models/`
**Responsibility:** Define the data structures the UI understands.

- Completely decoupled from backend responses — must not mirror DTOs.
- Field names reflect UI needs, not backend contracts.
- Immutable — the view reads models but never mutates them.
- Used exclusively within the hooks and views layers.

### `dtos/`
**Responsibility:** Define the exact data structures used to communicate with the backend.

- Reflect the shape of API requests and responses.
- No behavior — structure only.
- Used exclusively within the `apis/` and `hooks/` layers.
- Never passed to or used in the `views/` layer.

---

## Ground Rules for Code Generation

| Rule | Description |
|---|---|
| TypeScript only | All files must be `.ts` or `.tsx`. No `.js` or `.jsx` files. No `any` types. |
| No direct API calls from views | A component that imports from `apis/` is an architecture violation. |
| No raw DTOs returned from hooks | A hook that returns untransformed backend data is an architecture violation. |
| Models must not mirror DTOs | Model fields should reflect UI needs. Fields named after backend keys are a likely violation. |
| Every feature requires all layers | New features must include: one hook, one or more models, one or more DTOs, and one api function. The view consumes only the hook. |
| Error handling belongs to hooks | Hooks catch errors from the api layer and expose them as structured state. The view never catches errors itself. |

---

## Feature Checklist

When adding a new feature, verify:

- [ ] One or more DTOs defined in `dtos/` matching the backend contract.
- [ ] One or more models defined in `models/` reflecting what the UI needs.
- [ ] One api function in `apis/` that receives and returns DTOs.
- [ ] One hook in `hooks/` that calls the api, transforms DTOs to models, handles errors, and returns `{ data, loading, error }`.
- [ ] One or more view components in `views/` that import only from `hooks/` and render based on the exposed state.
