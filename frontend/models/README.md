# models/

Models are the data structures that the UI understands. They represent the frontend's own understanding of the domain.

## Responsibilities

- Define the shape of data consumed by view components.
- Represent UI-centric concepts, not backend contracts.

## Rules

- **Completely decoupled from DTOs.** Models must not mirror DTO structures. Field names should reflect what the UI needs, not what the backend returns.
- **No behavior.** Models are plain data structures — no methods, no side effects.
- **Immutable.** The view reads models; it never mutates them.
- **Used only in `hooks/` and `views/`.** The `apis/` layer never touches models.

## Example

```ts
// BAD: mirrors the DTO — field names taken directly from the backend response
interface UserModel {
  user_id: string;       // snake_case backend key
  first_name: string;    // backend key
}

// GOOD: reflects what the UI actually needs
interface UserModel {
  id: string;
  displayName: string;   // derived/composed from backend data in the hook
  isAdmin: boolean;      // derived from backend role/permissions
}
```
