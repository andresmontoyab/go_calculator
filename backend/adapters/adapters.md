# Adapters Layer

The adapters layer **translates between the application and the outside world**. It implements the port interfaces defined in `application/` and converts external I/O (HTTP, DB, messages) into application commands and results.

## Sub-packages

```
adapters/
├── http/           # HTTP handlers — one file per use case
├── db/             # Repository implementations (SQL, etc.)
└── messaging/      # Message consumers/producers (if needed)
```

Each sub-package has a single responsibility. `http/` never touches the database. `db/` never reads HTTP headers.

## HTTP Handlers

An HTTP handler is responsible for exactly three things, in order:

1. **Parse** — decode the request into an application command
2. **Execute** — call the use case
3. **Translate** — map the result or error to an HTTP response

```go
// adapters/http/divide_handler.go
package http

import (
    "encoding/json"
    "errors"
    "net/http"

    "calculator/application"
    "calculator/domain"
)

type divideRequest struct {
    A float64 `json:"a"`
    B float64 `json:"b"`
}

func DivideHandler(uc application.DivideUseCase) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // 1. Parse
        var req divideRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, "invalid request body", http.StatusBadRequest)
            return
        }

        // 2. Execute
        result, err := uc.Execute(application.DivideCommand{A: req.A, B: req.B})

        // 3. Translate
        if err != nil {
            switch {
            case errors.Is(err, domain.ErrDivisionByZero):
                http.Error(w, "division by zero", http.StatusUnprocessableEntity)
            default:
                http.Error(w, "internal server error", http.StatusInternalServerError)
            }
            return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(result)
    }
}
```

**Error translation is the only place in the entire codebase where domain errors are mapped to HTTP status codes.**

## DB Repositories

A DB repository implements a port interface defined in `application/`. The compiler enforces the contract — if the interface changes, the build breaks:

```go
// adapters/db/calculation_repository.go
package db

import (
    "database/sql"
    "calculator/application"
)

// Verify at compile time that SQLCalculationRepository satisfies the port.
var _ application.CalculationRepository = (*SQLCalculationRepository)(nil)

type SQLCalculationRepository struct {
    db *sql.DB
}

func NewSQLCalculationRepository(db *sql.DB) *SQLCalculationRepository {
    return &SQLCalculationRepository{db: db}
}

func (r *SQLCalculationRepository) Save(result application.DivideResult) error {
    _, err := r.db.Exec("INSERT INTO calculations (value) VALUES (?)", result.Value)
    return err  // return raw DB error; application layer will wrap it with context
}

func (r *SQLCalculationRepository) FindByID(id string) (application.DivideResult, error) {
    var val float64
    err := r.db.QueryRow("SELECT value FROM calculations WHERE id = ?", id).Scan(&val)
    if err != nil {
        return application.DivideResult{}, err
    }
    return application.DivideResult{Value: val}, nil
}
```

The `var _ interface = (*Type)(nil)` line is a compile-time interface assertion. Use it in every adapter that implements a port.

## No-Business-Logic Rule

**If there is an `if` statement enforcing a business rule in an adapter, it is in the wrong place.**

Business rules belong in `domain/`. Adapters only enforce protocol constraints (malformed JSON, missing fields). Examples:

| Logic | Correct layer |
|---|---|
| `if b == 0 { return ErrDivisionByZero }` | `domain/` |
| `if req.A > 1000 { return ErrOperandTooLarge }` | `domain/` |
| `if err := json.Decode(&req); err != nil { 400 }` | `adapters/http/` — protocol, not business rule |
| `if r.Body == nil { 400 }` | `adapters/http/` — protocol, not business rule |

**Permitted exception**: adapters may import `domain/` for the sole purpose of inspecting domain errors with `errors.Is(err, domain.ErrX)`. This is not a business rule — it is error translation.

## Testing HTTP Handlers

Use `net/http/httptest` and inject a fake use case:

```go
// adapters/http/divide_handler_test.go
package http_test

import (
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"

    "calculator/application"
    "calculator/domain"
    adapthttp "calculator/adapters/http"
)

type fakeDivideUseCase struct {
    result application.DivideResult
    err    error
}

func (f fakeDivideUseCase) Execute(_ application.DivideCommand) (application.DivideResult, error) {
    return f.result, f.err
}

func TestDivideHandler(t *testing.T) {
    tests := []struct {
        name       string
        body       string
        fakeResult application.DivideResult
        fakeErr    error
        wantStatus int
    }{
        {
            name:       "success",
            body:       `{"a":10,"b":2}`,
            fakeResult: application.DivideResult{Value: 5},
            wantStatus: http.StatusOK,
        },
        {
            name:       "division by zero",
            body:       `{"a":10,"b":0}`,
            fakeErr:    domain.ErrDivisionByZero,
            wantStatus: http.StatusUnprocessableEntity,
        },
        {
            name:       "bad request",
            body:       `not json`,
            wantStatus: http.StatusBadRequest,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            uc := fakeDivideUseCase{result: tt.fakeResult, err: tt.fakeErr}
            handler := adapthttp.DivideHandler(uc)

            req := httptest.NewRequest(http.MethodPost, "/divide", strings.NewReader(tt.body))
            rec := httptest.NewRecorder()
            handler(rec, req)

            if rec.Code != tt.wantStatus {
                t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
            }
        })
    }
}
```

No real DB, no real network. The fake use case is defined in the test file.

## Golden Path: Add a New Adapter

**Example: add `ModuloHandler`**

**1. Create the handler file**

```go
// adapters/http/modulo_handler.go
func ModuloHandler(uc application.ModuloUseCase) http.HandlerFunc { ... }
```

Parse → execute → translate errors with `errors.Is`.

**2. Write a table-driven test with a fake use case**

**3. Register the route in `cmd/api/main.go`**

```go
mux.HandleFunc("/modulo", adapthttp.ModuloHandler(moduloUC))
```

**If you also need a DB adapter**, implement the port interface, add the compile-time assertion, and inject it into the use case in `cmd/api/main.go`.
