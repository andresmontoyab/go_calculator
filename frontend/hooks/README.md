# hooks/

This layer manages component lifecycle, orchestrates API calls, transforms data, and owns error handling.

## Responsibilities

- Call the `apis/` layer to fetch or mutate backend data.
- Transform DTOs into models before exposing data to the view.
- Transform models into DTOs when sending data to the api layer.
- Catch all errors from the api layer and expose them as structured state.
- Return a consistent state shape to the view: `{ data, loading, error }`.

## Rules

- **Never return raw DTOs to the view.** All data exposed to the view must be a model.
- **Never let errors propagate to the view.** Catch them here and surface as `error: string | null`.
- **Never import from `views/`.** Data flows one way: view consumes hooks, not the other way around.
- **Never call the backend directly.** All HTTP communication goes through `apis/`.

## Expected pattern

```tsx
export function useSomeFeature() {
  const [data, setData] = useState<SomeModel | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    setLoading(true);
    fetchSomething()                      // api function → returns DTO
      .then(dto => setData(toModel(dto))) // transform to model
      .catch(err => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  return { data, loading, error };
}
```
