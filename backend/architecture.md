# Architecture

## Dependency Rule

Dependencies flow **inward only**:

```
┌─────────────────────────────────────┐
│             adapters/               │  HTTP, DB, messaging
│  (knows about application + domain) │
└──────────────┬──────────────────────┘
               │
               ▼
┌─────────────────────────────────────┐
│            application/             │  Use cases, port interfaces
│       (knows about domain only)     │
└──────────────┬──────────────────────┘
               │
               ▼
┌─────────────────────────────────────┐
│              domain/                │  Business rules, domain errors
│        (knows about nothing)        │
└─────────────────────────────────────┘
```

**The rule**: a layer may only import layers below it. `domain/` has zero imports from this project. `application/` imports only `domain/`. `adapters/` may import both.

Violations of this rule are architectural bugs — fix them immediately.

## Layer Responsibilities

| Layer | What it does | What it never does |
|---|---|---|
| `domain/` | Defines business rules, operations, domain errors | Knows about HTTP, DB, or external libs |
| `application/` | Orchestrates domain + ports via use cases | Implements ports, knows about HTTP |
| `adapters/` | Implements ports, translates I/O, maps errors to HTTP | Contains business rules |

## Cross-Cutting Concerns

### Error Handling

Errors are Go return values — never panics. Three rules govern how errors move through the system:

**1. Definition — Domain layer**

All business-rule errors are sentinel variables in `domain/`:

```go
// domain/errors.go
var (
    ErrDivisionByZero = errors.New("division by zero")
    ErrInvalidOperand = errors.New("invalid operand")
)
```

**2. Propagation — Application layer**

Domain errors pass through unchanged. Infrastructure errors (DB, HTTP clients) get wrapped with context:

```go
// application/divide_use_case.go
result, err := c.calculator.Divide(cmd.A, cmd.B)
if err != nil {
    return DivideResult{}, err  // domain error: pass through as-is
}

rows, err := c.repo.Save(result)
if err != nil {
    return DivideResult{}, fmt.Errorf("divideUseCase.Save: %w", err)  // infra error: wrap
}
```

**3. Translation — Adapters layer**

Only adapters convert errors to protocol-specific responses. Use `errors.Is()` — never compare `err.Error()` strings:

```go
// adapters/http/divide_handler.go
result, err := uc.Execute(cmd)
if err != nil {
    switch {
    case errors.Is(err, domain.ErrDivisionByZero):
        http.Error(w, "division by zero", http.StatusUnprocessableEntity)
    default:
        http.Error(w, "internal error", http.StatusInternalServerError)
    }
    return
}
```

**Key principles:**
- Always `return value, error` — never panic for business errors
- Use `errors.Is()` / `errors.As()` for inspection — they unwrap chains created by `%w`
- Use `%w` (not `%v`) in `fmt.Errorf` whenever the caller may need to inspect the wrapped error
- No layer below Adapters ever knows about HTTP status codes

### Configuration

Config is loaded once at startup in `cmd/api/main.go` and injected into layers as plain structs. Domain and Application layers never read environment variables or config files directly.

### Data Mapping

Each layer owns its own data types. There are no shared DTOs that cross layer boundaries. Adapters map incoming JSON to Application command structs; Application maps domain results to its own result structs. This keeps layers independently evolvable.

## End-to-End Golden Path: Add Modulo Operation

This example walks through adding a `Modulo` operation across all four layers in the correct dependency order.

### Step 1 — Domain

Define the business rule and its error:

```go
// domain/errors.go
var ErrModuloByZero = errors.New("modulo by zero")

// domain/calculator.go
func (c Calculator) Modulo(a, b Operand) (CalculationResult, error) {
    if b == 0 {
        return CalculationResult{}, ErrModuloByZero
    }
    return CalculationResult{Value: float64(int(a) % int(b))}, nil
}
```

Write a unit test alongside the source (`domain/calculator_test.go`). No mocks — pure logic.

### Step 2 — Application

Define the use case. If an external port is needed (e.g., persisting results), define the interface here:

```go
// application/modulo_use_case.go
type ModuloCommand struct {
    A, B float64
}

type ModuloResult struct {
    Value float64
}

type ModuloUseCase struct {
    calculator domain.Calculator
}

func (uc ModuloUseCase) Execute(cmd ModuloCommand) (ModuloResult, error) {
    result, err := uc.calculator.Modulo(domain.Operand(cmd.A), domain.Operand(cmd.B))
    if err != nil {
        return ModuloResult{}, err  // domain.ErrModuloByZero passes through
    }
    return ModuloResult{Value: result.Value}, nil
}
```

Write a unit test using a fake in-memory `Calculator` — no real I/O.

### Step 3 — Adapters

Add the HTTP handler. This is the only place `domain.ErrModuloByZero` is mapped to a status code:

```go
// adapters/http/modulo_handler.go
func ModuloHandler(uc application.ModuloUseCase) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var req struct{ A, B float64 }
        json.NewDecoder(r.Body).Decode(&req)

        result, err := uc.Execute(application.ModuloCommand{A: req.A, B: req.B})
        if err != nil {
            switch {
            case errors.Is(err, domain.ErrModuloByZero):
                http.Error(w, "modulo by zero", http.StatusUnprocessableEntity)
            default:
                http.Error(w, "internal error", http.StatusInternalServerError)
            }
            return
        }
        json.NewEncoder(w).Encode(result)
    }
}
```

Test with `httptest` — inject a fake use case.

### Step 4 — Wire in `cmd/api/main.go`

```go
calc := domain.NewCalculator()
moduloUC := application.ModuloUseCase{Calculator: calc}
mux.HandleFunc("/modulo", adapters.ModuloHandler(moduloUC))
```

### Step 5 — Integration test (optional but recommended)

Add a test in `tests/integration/` with `//go:build integration` that sends a real HTTP request and verifies the full stack.

---

Each step is verifiable independently. If Step 1 tests pass, the domain contract is solid before you touch the other layers.
