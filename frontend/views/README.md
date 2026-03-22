# views/

This layer is exclusively responsible for rendering UI and reacting to user interactions.

## Responsibilities

- Render UI based on state received from hooks.
- Invoke hook functions in response to user events (clicks, form submissions, etc.).
- Conditionally render content, spinners, or error messages based on `loading` and `error` state exposed by hooks.

## Rules

- **Only import from `hooks/`.** Never import from `apis/`, `dtos/`, or transform data directly.
- **Never catch errors.** Error handling belongs to the hook. The view only reads and renders the `error` state.
- **No business logic.** Rendering decisions (show/hide, enabled/disabled) are allowed, but data transformation is not.
- **No direct backend communication** of any kind.

## Expected pattern

```tsx
const { data, loading, error } = useSomeFeature();

if (loading) return <Spinner />;
if (error) return <ErrorMessage message={error} />;
return <FeatureComponent data={data} />;
```
