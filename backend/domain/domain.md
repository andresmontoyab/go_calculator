# Domain Layer

The domain layer contains **pure business logic**. It has no knowledge of HTTP, databases, message brokers, or any external system. It is the innermost layer — nothing in this project imports it except `application/` and `adapters/` (for error sentinel access only).

## Building Blocks

### Value Objects

Immutable types that represent a concept with no identity. Equality is based on value, not reference.

```go
// domain/operand.go
type Operand float64
```

Use a named type (not a type alias) so the compiler enforces correct usage at call sites.

### Aggregates / Domain Services

For a calculator, the primary domain object is a service — it has no persistent identity, only behavior:

```go
// domain/calculator.go
type Calculator struct{}

func NewCalculator() Calculator {
    return Calculator{}
}

type CalculationResult struct {
    Value float64
}

func (c Calculator) Add(a, b Operand) (CalculationResult, error) {
    return CalculationResult{Value: float64(a + b)}, nil
}

func (c Calculator) Divide(a, b Operand) (CalculationResult, error) {
    if b == 0 {
        return CalculationResult{}, ErrDivisionByZero
    }
    return CalculationResult{Value: float64(a / b)}, nil
}
```

### Domain Errors

Sentinel errors defined as package-level variables. They represent business rule violations that callers can check with `errors.Is()`:

```go
// domain/errors.go
package domain

import "errors"

var (
    ErrDivisionByZero = errors.New("division by zero")
    ErrInvalidOperand = errors.New("invalid operand")
)
```

**Rules:**
- Always use `errors.New` — not custom struct types, unless you need to carry additional data
- Name errors with the `Err` prefix
- Define every domain error here, not in application or adapters

## Hard Constraints

| Constraint | Reason |
|---|---|
| Zero imports from `application/` or `adapters/` | Enforces inward-only dependency rule |
| No `net/http`, `database/sql`, or third-party libs | Domain must be portable and testable in isolation |
| No `context.Context` parameters | Domain operations are pure; context belongs to I/O boundaries |
| No repository interfaces | Interfaces belong in `application/` (the layer that needs them) |
| No DTOs or JSON tags | Domain types are not wire formats |

Run `go list -deps ./domain/...` and verify the output contains only standard library packages.

## Golden Path: Add a New Operation

**Example: add `Subtract`**

**1. Define the error (if needed)**

```go
// domain/errors.go — add if the operation can fail
// (Subtract never returns an error, so skip this step)
```

**2. Implement the operation**

```go
// domain/calculator.go
func (c Calculator) Subtract(a, b Operand) (CalculationResult, error) {
    return CalculationResult{Value: float64(a - b)}, nil
}
```

**3. Write a unit test alongside the source**

```go
// domain/calculator_test.go
func TestCalculator_Subtract(t *testing.T) {
    calc := NewCalculator()

    tests := []struct {
        name    string
        a, b    Operand
        want    float64
        wantErr error
    }{
        {"positive result", 10, 3, 7, nil},
        {"negative result", 3, 10, -7, nil},
        {"zero result", 5, 5, 0, nil},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := calc.Subtract(tt.a, tt.b)
            if !errors.Is(err, tt.wantErr) {
                t.Fatalf("err = %v, want %v", err, tt.wantErr)
            }
            if got.Value != tt.want {
                t.Errorf("Value = %v, want %v", got.Value, tt.want)
            }
        })
    }
}
```

**No mocks.** Domain tests call real domain code. If you feel the urge to mock something here, the dependency points in the wrong direction.

**4. Run**

```bash
go test ./domain/...
```

Once domain tests are green, proceed to the Application layer.
