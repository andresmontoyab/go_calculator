# Application Layer

The application layer contains **use cases** — the actions the system can perform. It orchestrates domain objects and external ports. It knows about the domain but has no knowledge of HTTP, databases, or any specific I/O technology.

## Ports Pattern

A **port** is an interface defined in the application layer that describes what external capability a use case needs. The concrete implementation lives in `adapters/`.

```
application/
├── ports.go          # All port interfaces for this service
├── divide_use_case.go
└── multiply_use_case.go
```

```go
// application/ports.go
package application

// CalculationRepository is the port for persisting results.
// The implementation lives in adapters/db/.
type CalculationRepository interface {
    Save(result CalculationResult) error
    FindByID(id string) (CalculationResult, error)
}
```

**Rule**: interfaces belong in the layer that *uses* them, not the layer that *implements* them. This keeps application/ independent of any specific adapter.

## Use Case Structure

Each use case is a struct with a single `Execute` method. Constructor injection carries dependencies:

```go
// application/divide_use_case.go
package application

import (
    "fmt"
    "calculator/domain"
)

// DivideCommand is the input to the use case (the Application's public API).
type DivideCommand struct {
    A float64
    B float64
}

// DivideResult is the output of the use case.
type DivideResult struct {
    Value float64
}

// DivideUseCase orchestrates a division operation.
type DivideUseCase struct {
    Calculator domain.Calculator
    Repo       CalculationRepository  // optional: only if persistence is needed
}

func (uc DivideUseCase) Execute(cmd DivideCommand) (DivideResult, error) {
    result, err := uc.Calculator.Divide(domain.Operand(cmd.A), domain.Operand(cmd.B))
    if err != nil {
        return DivideResult{}, err  // domain.ErrDivisionByZero passes through unchanged
    }

    if uc.Repo != nil {
        if err := uc.Repo.Save(DivideResult{Value: result.Value}); err != nil {
            return DivideResult{}, fmt.Errorf("DivideUseCase.Save: %w", err)
        }
    }

    return DivideResult{Value: result.Value}, nil
}
```

## Command and Result Types

`Command` and `Result` structs are the **public API** of the application layer. Adapters build commands from HTTP requests and build HTTP responses from results. The domain's types never leak to adapters directly.

| Type | Purpose |
|---|---|
| `XxxCommand` | Input to a use case — validated, typed parameters |
| `XxxResult` | Output from a use case — ready for the adapter to encode |

## Error Rules

| Source | Action |
|---|---|
| Domain error (e.g., `domain.ErrDivisionByZero`) | Return as-is — do not wrap |
| Infrastructure error (DB, external API) | Wrap with `fmt.Errorf("useCaseName.operation: %w", err)` |

The adapter uses `errors.Is(err, domain.ErrX)` to detect domain errors. Wrapping a domain error with `%w` is safe — `errors.Is` unwraps chains — but unnecessary wrapping adds noise. Pass domain errors through cleanly.

**Never** return HTTP status codes, JSON payloads, or protocol-specific types from this layer.

## Testing with Fakes

Use cases are tested with **in-memory fake implementations** of port interfaces. Fakes live in the test file, not in a separate package:

```go
// application/divide_use_case_test.go
package application_test

import "testing"
import "errors"
import "calculator/domain"
import "calculator/application"

// fakeRepo is an in-memory fake that satisfies CalculationRepository.
type fakeRepo struct {
    saved []application.DivideResult
    err   error  // set to simulate failures
}

func (f *fakeRepo) Save(r application.DivideResult) error {
    if f.err != nil {
        return f.err
    }
    f.saved = append(f.saved, r)
    return nil
}

func (f *fakeRepo) FindByID(id string) (application.DivideResult, error) {
    return application.DivideResult{}, nil
}

func TestDivideUseCase_Execute(t *testing.T) {
    calc := domain.NewCalculator()

    tests := []struct {
        name    string
        a, b    float64
        wantVal float64
        wantErr error
    }{
        {"happy path", 10, 2, 5, nil},
        {"division by zero", 10, 0, 0, domain.ErrDivisionByZero},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            repo := &fakeRepo{}
            uc := application.DivideUseCase{Calculator: calc, Repo: repo}
            result, err := uc.Execute(application.DivideCommand{A: tt.a, B: tt.b})

            if !errors.Is(err, tt.wantErr) {
                t.Fatalf("err = %v, want %v", err, tt.wantErr)
            }
            if err == nil && result.Value != tt.wantVal {
                t.Errorf("Value = %v, want %v", result.Value, tt.wantVal)
            }
        })
    }
}
```

**No real DB, no real HTTP.** Fakes are fast, deterministic, and require no setup.

## Golden Path: Add a New Use Case

**Example: add `MultiplyUseCase`**

**1. Define the port (if the use case needs external I/O)**

If `Multiply` only calls the domain and returns, skip this step. If it needs to persist, add to `ports.go`.

**2. Implement the use case**

```go
// application/multiply_use_case.go
type MultiplyCommand struct{ A, B float64 }
type MultiplyResult struct{ Value float64 }

type MultiplyUseCase struct {
    Calculator domain.Calculator
}

func (uc MultiplyUseCase) Execute(cmd MultiplyCommand) (MultiplyResult, error) {
    result, err := uc.Calculator.Multiply(domain.Operand(cmd.A), domain.Operand(cmd.B))
    if err != nil {
        return MultiplyResult{}, err
    }
    return MultiplyResult{Value: result.Value}, nil
}
```

**3. Write a test with a fake**

Follow the pattern in the testing section above. Table-driven tests are the project convention.

**4. Wire it in `cmd/api/main.go`**

```go
multiplyUC := application.MultiplyUseCase{Calculator: calc}
mux.HandleFunc("/multiply", adapters.MultiplyHandler(multiplyUC))
```
