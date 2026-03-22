# Used Prompts

A record of the prompts used to generate this project with AI assistance.

---

## Backend: Initial Architecture Setup

> I am starting this new project, and the first thing that I want to do is to create a very defined architecture guidelines that in the feature you can follow to accelerate the development process, starting with the backend.
>
> I would like to have a backend based on clean architecture, so we will have three layers,
>
> **Adapters:** in this layer we are going to have things like rest endpoint, database implementations, messaging listeners and all of the implementation stuff that are not actually related to our domain, example REST api.
>
> **Application:** in this layer we are going to have ports that let us communicate with the adapters layer but without coupling, but the main responsibility is going to the creation of usecase, usecase should call the domain aggregates, but they should not perform the domain logic.
>
> **Domain:** domain layer is the most important layer, in this one we are going to have our business rules, we should try keep this as clean as possible, and we never should couple our domain with application or adapters concerns, the reason why is because we can change our implementation (db) but this does not mean changing our business rules.
>
> Based on the above description I want you to populate the .md inside of each folder with a well defined description and a golden path that you can use later to add more requirements.
>
> There is one missing layer that I forget and is very important, test layer, the test layer will be focusing in ensuring that our application is actually doing what it should, we will focus mainly in testing the domain and the application layer, this is because in these two layers is where the most important information about the system rules relies, in the future we can discuss if we should test as well the test layer. Please take into consideration if there is any other advice related to this new project and if I miss something.

---

## Backend: Feature Requirements

> Based on the architectural definition in the project architecture.md, I want you to create the next requirements.
>
> In our adapter layer, we will need to create a new endpoint POST /calculate, this endpoint will have in the body and expression property, for example "1+2+3" o "2 * 3 / 1 + 2"
>
> ```
> body
> {
>   "expression": "0+1+ 2 + 3 * 4 * 6"
> }
> ```
>
> In the adapter layer, there is a first step expressionToOperationTranslator, we will have a struct call Operation
>
> ```go
> type Operation struct {
>     symbol string
>     value float64
> }
> ```
>
> Additional we will have a interface like Operable that will actually control the math of every single operation.
>
> ```go
> type Operable interface {
>     apply(initialValue float64, value float64) float64, error
> }
> ```
>
> The expressionToOperationTranslator should convert the expression in a list of Operations
>
> Examples:
>
> `"1+2"`
> - Operation(value=1, no symbol, apply -> return same value) this will be the starting point or base
> - Operation(value=2, +, apply -> return parameter + 2)
>
> `"1 + 2 + 3 * 5 * 6"`
> This new example is more complex, if you enter that expression in any calculator you will get 93, so we should be carefully with how to apply the operations
> - Operation(value=3, no symbol, apply -> return same value) starting point
> - Operation(value=5, *, apply -> return parameter * 5)
> - Operation(value=6, *, apply -> return parameter * 6)
> - Operation(value=2, +, apply -> return parameter + 2)
> - Operation(value=1, +, apply -> return parameter + 1)
>
> Now that I have explained the Operations concept, there is one more technical design, operation should have custom implementations like: Division, Substract, Sum, Multiplication
>
> And inside those implementations we should have the specific apply, in the apply every single operation must auto validate itself, for example if there is a division and the divider is 0, then an error must be returned.
>
> One very important requirement of the expressionToOperationTranslator is, it must ensure the operations order, mathematical speaking we have to follow an execution order if we change the order the result is different and incorrect, so every single Operation will have a priority, the most important is the starting point, and for now the multiplication and division have greater priority than sum and subtract.
>
> The translator also will have another responsibility, if the expression contains a symbol that is not supported for example "&", then it should return an error as second parameter, indicating the expression is incorrect.
>
> One other important thing is, the Operation concept for now is the most important one, it carries a lot of business logic, so it should go in the domain layer.
>
> Next step is to create the calculateUsecase, this usecase will receive the List of Operations and will return a result (float64) and an error.
>
> The task of the usecase is basically orchestrates the operations, so it must iterate over every single operation and carrying the state for example:
>
> ```
> Operation(value=3, no symbol, apply -> return same value) starting point
> Operation(value=5, *, apply -> return parameter * 5)
> Operation(value=6, *, apply -> return parameter * 6)
> Operation(value=2, +, apply -> return parameter + 2)
> Operation(value=1, +, apply -> return parameter + 1)
>
> # initial
> result = 0
> # first operation do apply(initial) -> return 3
> initial = 3
> # second operation do apply(initial) -> return initial * 5
> initial = 15
> # third operation do apply(initial) -> return initial * 6
> initial = 90
> # fourth operation do apply(initial) -> return initial + 2
> initial = 92
> # fifth operation do apply(initial) -> return initial + 1
> initial = 93
>
> result will be 93
> ```
>
> In the case that one applies return an error then the usecase should stop the process and retrieve the error without result.
>
> Make sure to add unit test, ideally for this classes: Operations and Operable implementations, UseCases.

---

## Backend: Clean Code Guidelines

> Based on the following items, please create a clean-code.md that helps the AI to write cleaner code.
>
> - `return func(w http.ResponseWriter, r *http.Request)` — w and r must be more semantic, lets avoid abbreviations as much as possible
> - `for _, tt := range tests` — What is tt? Change to a more meaningful name
> - I tried to understand the next code but I was not able, lets add semantic expression:
>
> ```go
> if unicode.IsDigit(ch) || ch == '.' {
>     j := i
>     for j < len(s) && (unicode.IsDigit(rune(s[j])) || s[j] == '.') {
>         j++
>     }
>     tokens = append(tokens, s[i:j])
>     i = j
>     continue
> }
> ```

---

## Frontend: Initial Architecture Setup

> I am setting up the architecture for a new frontend project. Before writing any code, I want to establish clear architectural boundaries so that AI tools can easily understand the purpose of each layer and generate consistent, well-structured code when adding new features.
>
> The architecture follows a strict unidirectional data flow:
>
> ```
> view → hooks → apis → backend
>          ↕
>       dto ↔ model
> ```
>
> **Layers**
>
> **view** — This layer is exclusively responsible for rendering UI and reacting to user interactions. Components in this layer receive data from hooks and render it. They also define trigger points (buttons, forms, events) that invoke hook functions. The view never calls the api layer directly, never transforms data, and never contains business logic. Based on the state exposed by hooks — including error and loading states — the view decides what to render, for example showing an error message, a spinner, or the actual content.
>
> **model** — Models are the data structures that the UI understands. They must be completely decoupled from backend responses and should never mirror DTOs directly. Models are immutable — the view reads them but never mutates them. The view can use model data to make rendering decisions, such as conditionally showing or hiding elements. Models represent the frontend's own understanding of the domain.
>
> **hooks** — This layer has three responsibilities: managing application and component lifecycle, executing API calls through the api layer, and transforming DTOs into models and vice versa. Hooks also own error handling — they catch errors from the api layer, and expose them as part of their returned state so the view can react accordingly. A hook never lets a raw error propagate to the view; instead it returns a structured state like `{ data, loading, error }`. The view then decides how to present that error state.
>
> **dto** — DTOs represent the exact data structures used to communicate with the backend. They reflect the shape of API requests and responses and should not be used outside the hooks layer. They have no behavior, only structure.
>
> **apis** — This layer defines all HTTP calls to the backend. It is the only layer allowed to communicate with external services. Functions here receive and return DTOs. They do not transform data, handle application state, or contain business logic. Error handling at the HTTP level (network errors, status codes) is surfaced to the hooks layer, which decides how to handle them.
>
> **Ground rules for code generation**
> - A component that imports from the api layer directly is a violation of the architecture.
> - A hook that returns raw backend data without transforming it to a model is a violation.
> - A model that has fields named after backend response keys is a likely violation — models should reflect UI needs, not backend contracts.
> - All new features must have one hook, one or more models, one or more DTOs, and one api function. The view consumes only the hook.
> - Error states are always handled in the hook and exposed to the view. The view never catches errors itself.
>
> Please create the required .md in the folder to express the architectural definitions that we have discussed.

---

## Frontend: Feature Requirements

> You are an expert React + TypeScript developer with deep knowledge of UI/UX and accessibility. Build a calculator application that matches the following visual design and functional requirements exactly.
>
> **Visual Design**
>
> The overall aesthetic is dark, minimal, and professional. The app background is a very dark navy (`#0a0f1e`) with a subtle dot-grid pattern overlay to add depth. The calculator card sits centered on the screen, has a dark blue rounded container (`border-radius: 16px`, `background #0d1b3e`), and a soft purple/blue glow border effect (`box-shadow: 0 0 0 1.5px #6c63ff40`).
>
> The display area is at the top of the card with two lines: a small secondary line showing the current expression in a muted color (`#ffffff50`, `font-size: 13px`), and a large primary line showing the current number or result (`font-size: 36px`, `font-weight: 300`, white). The display is right-aligned.
>
> The button grid is 4 columns. Operator buttons (`/`, `*`, `-`, `+`) are in the rightmost column and have a slightly lighter background than number buttons. Number buttons and the dot button share the same style: dark gray background (`#1e2a45`), white text, `border-radius: 10px`, no border. The equals button spans the full width of the grid, has a light gray/white background (`#dde3f0`), dark text, and slightly more height than the other buttons. The backspace button uses an icon or ⌫ symbol.
>
> All buttons have a subtle scale-down effect on press (`transform: scale(0.96)`) and a hover state that lightens the background slightly.
>
> In the top left corner of the card show a small label `MONOLITH CALC` in uppercase, muted, small font. In the top right corner show a history icon and a settings icon (non-functional, just for visual completeness).
>
> **Component Structure**
>
> ```
> Calculator.tsx         ← main container, holds all state
> CalculatorDisplay.tsx  ← renders expression and current value
> CalculatorButton.tsx   ← single reusable button
> CalculatorGrid.tsx     ← renders the 4x4 button layout
> useCalculator.ts       ← all logic and state
> calculatorApi.ts       ← HTTP call to backend
> types.ts               ← all TypeScript types and interfaces
> ```
>
> **Hook — useCalculator.ts**
>
> This hook owns all state and logic. It must expose:
>
> ```ts
> {
>   expression: string       // what shows in the secondary display line
>   displayValue: string     // what shows in the primary display line
>   isLoading: boolean
>   error: string | null
>   handleInput: (key: string) => void   // single entry point for all input
>   calculate: () => Promise<void>
>   clear: () => void
> }
> ```
>
> Internally the hook must handle:
> - Appending digits and operators to the expression
> - Removing the last character on backspace
> - Calling calculate() on Enter or =
> - Setting error if the API returns an error or the request fails
> - Clearing error as soon as the user starts typing again
> - Never allowing two consecutive operators
>
> **API — calculatorApi.ts**
>
> ```ts
> POST /calculate
> body: { expression: string }
> response: { result: number } | { error: string }
> ```
>
> The api function must return a typed response and throw a structured error that the hook can catch and expose as a readable string to the UI. It never returns raw backend responses — always maps to an internal type.
>
> **Keyboard Support**
>
> The calculator must support keyboard input. Use a `useEffect` in the hook with a `keydown` event listener. Valid keys are:
>
> | Key | Action |
> |-----|--------|
> | 0–9 | Append digit |
> | `.` | Append decimal point |
> | `+ - * /` | Append operator |
> | `Enter` or `=` | Execute calculation |
> | `Backspace` | Delete last character |
> | `Escape` | Clear everything |
> | Any other key | Ignore silently |
>
> **Error Handling**
>
> When an error occurs — either from the API returning an error field, a network failure, or an invalid expression — the primary display line must replace the current value with a short error message in a red/coral tone (`#ff6b6b`). The expression line stays visible. The user can dismiss the error by typing any valid key, which resumes normal operation.
>
> **Responsiveness**
>
> The calculator card must be centered both vertically and horizontally on all screen sizes. On desktop it has a fixed width of 320px. On mobile (below 480px) it stretches to 100vw with 16px padding on each side, and button font sizes and heights adjust slightly to be comfortable for touch. Use CSS media queries or Tailwind responsive prefixes.
>
> **TypeScript Requirements**
> - No use of `any`
> - All props must be typed with interfaces defined in `types.ts`
> - The API response must be a discriminated union:
>
> ```ts
> type CalculateResponse =
>   | { success: true; result: number }
>   | { success: false; error: string }
> ```
>
> **Constraints**
> - No external UI libraries — only React, TypeScript, and CSS modules or Tailwind
> - No `eval()` for expression evaluation — all calculation is delegated to the backend
> - The equals button and Enter key must be the only triggers for the API call
> - The hook is the only file allowed to call `calculatorApi.ts`
