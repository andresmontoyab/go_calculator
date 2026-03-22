# dtos/

DTOs (Data Transfer Objects) represent the exact data structures used to communicate with the backend.

## Responsibilities

- Define the shape of API request payloads and response bodies.
- Serve as the contract between the frontend and the backend API.

## Rules

- **Structure only.** No methods, no computed properties, no behavior.
- **Used only in `apis/` and `hooks/`.** DTOs must never reach the `views/` layer.
- **Mirror the backend contract exactly.** Field names, types, and nesting must match what the API sends and expects — including snake_case if that is what the backend uses.
- **Never passed to view components.** The hook transforms DTOs into models before the view consumes them.

## Example

```ts
// Response DTO — mirrors the backend JSON response exactly
interface UserResponseDto {
  user_id: string;
  first_name: string;
  last_name: string;
  role: "admin" | "viewer";
}

// Request DTO — mirrors what the backend expects in the request body
interface CreateUserRequestDto {
  first_name: string;
  last_name: string;
  role: "admin" | "viewer";
}
```
