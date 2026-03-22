# Architectural Decisions

## 1. Full Expression API over Individual Operation Endpoints

### Context

An alternative design would have exposed four separate endpoints — one each for Addition, Subtraction, Multiplication, and Division. For simple binary operations like `A + B` or `A * B`, this approach works perfectly. However, for complex expressions like `A + B * C * Y` — where operator precedence must be respected and the evaluation order is non-trivial — the situation becomes significantly more complicated.

### Decision

Accept a single expression string via `POST /calculate` and evaluate it entirely on the backend.

### Reasons

1. **Natural use case** — Evaluating full expressions is the most natural use case. Users typically type a complete formula and then calculate the result. Splitting expressions into individual operations would force clients to implement their own precedence logic, which is both error-prone and unnecessary.

2. **Client simplicity** — If another client (e.g., a mobile app) needs to consume this API, integration is simpler: the client only needs to send the expression string, and all evaluation logic is encapsulated on the backend.

---

## 2. AI-First Project

### Context

AI coding assistants can be powerful allies for speeding up development, but they can also be unreliable when they lack sufficient context about a project's structure and conventions.

### Decision

Treat AI tooling as a first-class collaborator by providing rich contextual `.md` files throughout the project.

### Reasoning

Multiple `.md` files were created across the project — covering architecture, domain rules, adapters, tests, and more — to explain to AI tools how to approach the codebase. While AI can be imprecise, it is a powerful tool that can significantly speed up development time. Investing in context files makes those tools far more effective and helps maintain consistency across AI-assisted contributions.
