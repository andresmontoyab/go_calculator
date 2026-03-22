# apis/

This layer defines all HTTP calls to the backend. It is the only layer allowed to communicate with external services.

## Responsibilities

- Execute HTTP requests (GET, POST, PUT, DELETE, etc.).
- Receive and return DTOs — nothing else.
- Surface HTTP-level errors (network failures, non-2xx responses) to the caller (hooks layer).

## Rules

- **Only import from `dtos/`.** Never import from `models/`, `hooks/`, or `views/`.
- **No data transformation.** Do not reshape, compute, or derive values from the response.
- **No application state.** Do not use or mutate any state outside the function scope.
- **No business logic.** Request construction and response forwarding only.

## Expected pattern

```ts
export async function fetchSomething(params: SomeRequestDto): Promise<SomeResponseDto> {
  const response = await fetch(`/api/something?id=${params.id}`);
  if (!response.ok) throw new Error(`HTTP ${response.status}`);
  return response.json() as Promise<SomeResponseDto>;
}
```
