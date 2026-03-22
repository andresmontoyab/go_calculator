# Calculator

A full-stack calculator application with a Go REST API backend and a React/TypeScript frontend. It evaluates arithmetic expressions respecting operator precedence.

---

## Prerequisites

| Tool | Version |
|------|---------|
| Go | 1.22+ |
| Node.js | 20+ |
| npm | 9+ |
| Docker + Docker Compose | any recent version (optional) |

---

## Running Locally

### Backend

```bash
cd backend
go run .
```

The server starts on `http://localhost:8080`.

### Frontend

```bash
cd frontend
npm install
npm run dev
```

The Vite dev server starts on `http://localhost:5173`. It automatically proxies `/calculate` requests to `http://localhost:8080`, so both services must be running.

---

## API Reference

### `POST /calculate`

Evaluates an arithmetic expression and returns the result.

**Request**

```http
POST /calculate
Content-Type: application/json

{
  "expression": "<arithmetic expression>"
}
```

Supported operators: `+`, `-`, `*`, `/`
Operator precedence is respected (`*` and `/` before `+` and `-`).

**Response — Success (200 OK)**

```json
{
  "result": 14
}
```

**Response — Error (4xx)**

```json
{
  "error": "<error message>"
}
```

| Status | Cause |
|--------|-------|
| `400 Bad Request` | Malformed JSON, unsupported operator, invalid operand |
| `405 Method Not Allowed` | Non-POST request |
| `422 Unprocessable Entity` | Division by zero |

---

### Examples

**Basic addition**

```bash
curl -X POST http://localhost:8080/calculate \
  -H "Content-Type: application/json" \
  -d '{"expression": "3 + 5"}'
```

```json
{"result": 8}
```

**Operator precedence**

```bash
curl -X POST http://localhost:8080/calculate \
  -H "Content-Type: application/json" \
  -d '{"expression": "1 + 2 + 3 * 5 * 6"}'
```

```json
{"result": 93}
```

> Evaluated as `1 + 2 + (3 * 5 * 6)` = `1 + 2 + 90` = `93`

**Division by zero (error)**

```bash
curl -X POST http://localhost:8080/calculate \
  -H "Content-Type: application/json" \
  -d '{"expression": "10 / 0"}'
```

```json
{"error": "division by zero"}
```

HTTP status: `422 Unprocessable Entity`

**Invalid expression (error)**

```bash
curl -X POST http://localhost:8080/calculate \
  -H "Content-Type: application/json" \
  -d '{"expression": "1 ^ 2"}'
```

HTTP status: `400 Bad Request`

---

## Running Tests

### Backend

```bash
cd backend
go test ./...
```

Run a specific package:

```bash
go test ./domain/...
go test ./application/...
go test ./adapters/http/...
```

### Frontend

```bash
cd frontend
npm test
```

Runs in watch mode by default. To run once:

```bash
npm test -- --run
```

---

## Coverage Report

### Backend

Generate and view an HTML coverage report:

```bash
cd backend
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

To print a per-function summary in the terminal:

```bash
go tool cover -func=coverage.out
```

Sample output:

```
calculator/adapters/http/calculate_handler.go:23:  CalculateHandler    90.0%
calculator/adapters/http/translator.go:26:          Translate           88.5%
calculator/application/calculate_use_case.go:10:   Execute             100.0%
calculator/domain/operation.go:15:                  Apply               100.0%
total:                                              (statements)         92.1%
```

### Frontend

```bash
cd frontend
npm run test:coverage
```

Vitest uses `@vitest/coverage-v8` and outputs a summary table in the terminal plus an HTML report in `frontend/coverage/index.html`.

Sample output:

```
 % Coverage report from v8
 File                        | % Stmts | % Branch | % Funcs | % Lines |
 ----------------------------|---------|----------|---------|---------|
 views/Calculator.tsx        |   95.00 |    90.00 |  100.00 |   95.00 |
 views/CalculatorButton.tsx  |  100.00 |   100.00 |  100.00 |  100.00 |
 views/CalculatorDisplay.tsx |  100.00 |   100.00 |  100.00 |  100.00 |
 views/CalculatorGrid.tsx    |  100.00 |   100.00 |  100.00 |  100.00 |
 ----------------------------|---------|----------|---------|---------|
 All files                   |   98.75 |    97.50 |  100.00 |   98.75 |
```

---

## Running with Docker

Both services can be started together using Docker Compose:

```bash
docker-compose up --build
```

| Service | URL |
|---------|-----|
| Frontend | `http://localhost` |
| Backend (direct) | `http://localhost:8080` |

The frontend (nginx) proxies `/calculate` requests to the backend container automatically.

To stop:

```bash
docker-compose down
```

To rebuild from scratch:

```bash
docker-compose up --build --force-recreate
```
