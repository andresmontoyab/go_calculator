# Tests

This document defines the testing strategy for the calculator backend: where tests live, what they test, and how to run them.

## Testing Pyramid

```
          ┌──────────────┐
          │  Integration │  tests/integration/ — full stack, real I/O
          │    tests     │  (slowest, fewest)
          └──────┬───────┘
                 │
        ┌────────┴────────┐
        │  Adapter unit   │  adapters/**/*_test.go — httptest fakes
        │     tests       │
        └────────┬────────┘
                 │
       ┌─────────┴─────────┐
       │  Application unit │  application/**/*_test.go — in-memory fakes
       │      tests        │
       └─────────┬─────────┘
                 │
      ┌──────────┴──────────┐
      │   Domain unit tests │  domain/**/*_test.go — pure logic, no mocks
      │   (fastest, most)   │
      └─────────────────────┘
```

More tests at the bottom, fewer at the top. A well-tested domain means integration tests only need to verify wiring.

## Where Tests Live

| Test type | Location | Convention |
|---|---|---|
| Domain unit | `domain/calculator_test.go` | Alongside source |
| Application unit | `application/divide_use_case_test.go` | Alongside source |
| Adapter unit | `adapters/http/divide_handler_test.go` | Alongside source |
| Integration | `tests/integration/divide_test.go` | Separate folder, build tag |

Go convention: `_test.go` files alongside the source they test. The `tests/integration/` folder is the only exception — it lives separately because it crosses layer boundaries.

## Running Tests

```bash
# All unit tests
go test ./...

# With race detector (recommended in CI)
go test -race ./...

# Specific layer
go test ./domain/...
go test ./application/...
go test ./adapters/...

# Integration tests only (opt-in)
go test -tags integration ./tests/integration/...

# Integration tests + unit tests
go test -tags integration ./...
```

Integration tests are excluded from `go test ./...` by default via a build tag. This keeps the default test run fast and free of external dependencies.

## Unit Tests by Layer

### Domain Unit Tests

No mocks. No fakes. Call real domain functions and assert on results:

```go
// domain/calculator_test.go
package domain_test

import (
    "errors"
    "testing"
)

func TestCalculator_Divide(t *testing.T) {
    calc := NewCalculator()

    tests := []struct {
        name    string
        a, b    Operand
        want    float64
        wantErr error
    }{
        {"happy path", 10, 2, 5, nil},
        {"division by zero", 10, 0, 0, ErrDivisionByZero},
        {"divide by negative", 10, -2, -5, nil},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := calc.Divide(tt.a, tt.b)
            if !errors.Is(err, tt.wantErr) {
                t.Fatalf("err = %v, want %v", err, tt.wantErr)
            }
            if err == nil && got.Value != tt.want {
                t.Errorf("Value = %v, want %v", got.Value, tt.want)
            }
        })
    }
}
```

If you feel the urge to mock here, the dependency is pointing in the wrong direction.

### Application Unit Tests

Test use cases with **fake port implementations** written directly in the test file. Fakes are simple structs that satisfy the port interface:

```go
// application/divide_use_case_test.go
package application_test

type fakeRepo struct {
    saved []DivideResult
    err   error
}

func (f *fakeRepo) Save(r DivideResult) error {
    if f.err != nil { return f.err }
    f.saved = append(f.saved, r)
    return nil
}

func (f *fakeRepo) FindByID(id string) (DivideResult, error) {
    return DivideResult{}, nil
}
```

Fakes are not mocks — they have real (simple) behavior. They never use a mocking library.

### Adapter Unit Tests

Test HTTP handlers with `net/http/httptest`. Inject a fake use case that satisfies the same interface the real handler expects:

```go
// adapters/http/divide_handler_test.go
req := httptest.NewRequest(http.MethodPost, "/divide", strings.NewReader(`{"a":10,"b":2}`))
rec := httptest.NewRecorder()
DivideHandler(fakeUseCase{result: DivideResult{Value: 5}})(rec, req)

if rec.Code != http.StatusOK { ... }
```

No real network, no real DB, no real use case.

## Integration Tests

Integration tests live in `tests/integration/` and require a build tag to run:

```go
// tests/integration/divide_test.go
//go:build integration

package integration_test

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"

    // Import and wire the real stack
    "calculator/adapters/db"
    adapthttp "calculator/adapters/http"
    "calculator/application"
    "calculator/domain"
)

func TestDivide_Integration(t *testing.T) {
    // Wire the real stack (in-memory DB or test DB)
    calc := domain.NewCalculator()
    uc := application.DivideUseCase{Calculator: calc}
    handler := adapthttp.DivideHandler(uc)

    srv := httptest.NewServer(handler)
    defer srv.Close()

    resp, err := http.Post(srv.URL, "application/json",
        strings.NewReader(`{"a":10,"b":2}`))
    if err != nil {
        t.Fatal(err)
    }

    if resp.StatusCode != http.StatusOK {
        t.Fatalf("status = %d, want 200", resp.StatusCode)
    }

    var result struct{ Value float64 }
    json.NewDecoder(resp.Body).Decode(&result)
    if result.Value != 5 {
        t.Errorf("Value = %v, want 5", result.Value)
    }
}
```

**Integration test setup checklist:**
- Add `//go:build integration` as the first line (before `package`)
- Use a real (or test-scoped) database — never mock in integration tests
- Clean up test data in `t.Cleanup()` or use a dedicated test schema
- Keep integration tests deterministic — no reliance on external state from previous runs

## Project-Wide Test Conventions

| Convention | Rule |
|---|---|
| Test style | Table-driven tests (`tests := []struct{...}`) for all tests with multiple cases |
| Error assertions | `errors.Is(err, target)` — never `err.Error() == "string"` |
| Mock policy | No mocking libraries — use hand-written fakes that satisfy interfaces |
| Test naming | `Test<Type>_<Method>` e.g. `TestCalculator_Divide`, `TestDivideUseCase_Execute` |
| Subtest naming | Descriptive snake_case: `"division_by_zero"`, `"happy_path"` |
| Build tags | Only integration tests use `//go:build integration` |
| Parallel tests | Mark independent subtests with `t.Parallel()` for faster CI runs |

## CI Recommendation

Run two test stages:

```bash
# Stage 1: fast, always-on
go test -race ./...

# Stage 2: integration (requires DB/service to be up)
go test -race -tags integration ./tests/integration/...
```

Stage 1 must pass before Stage 2 runs. Never skip Stage 1 because "integration tests cover it anyway" — the pyramid exists for speed.
