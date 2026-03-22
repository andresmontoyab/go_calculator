# Clean Code Conventions

This guide governs naming and readability for code written in this project.
It extends `architecture.md` — architectural rules take precedence over these.

Apply these rules to **new code** and to existing code **only when it is already being modified**.
Do not rename variables in untouched files — unnecessary diffs obscure meaningful changes.

---

## 1. HTTP Handler Parameters

**Rule**: Use `responseWriter` and `request` instead of `w` and `r`.

```go
// Avoid
return func(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    }
}

// Prefer
return func(responseWriter http.ResponseWriter, request *http.Request) {
    if request.Method != http.MethodPost {
        http.Error(responseWriter, "method not allowed", http.StatusMethodNotAllowed)
    }
}
```

**Why**: `responseWriter` makes the intent explicit — it is the channel through which
the HTTP response is written. `request` makes it clear this is the full incoming
request object, not just a path or body.

---

## 2. Table-Driven Test Loop Variable

**Rule**: Use `testCase` instead of `tt`.

```go
// Avoid
for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) { ... })
}

// Prefer
for _, testCase := range tests {
    t.Run(testCase.name, func(t *testing.T) { ... })
}
```

**Why**: `tt` is Go shorthand convention but gives no hint that it represents a
single test scenario. `testCase` immediately communicates what the variable holds
to anyone reading the loop body.

---

## 3. Tokenizer / Index Variables

**Rule**: Replace single-letter scan variables with descriptive names.

```go
// Avoid
s := strings.TrimSpace(expression)
i := 0
for i < len(s) {
    ch := rune(s[i])
    if unicode.IsDigit(ch) || ch == '.' {
        j := i
        for j < len(s) && (unicode.IsDigit(rune(s[j])) || s[j] == '.') {
            j++
        }
        tokens = append(tokens, s[i:j])
        i = j
        continue
    }
}

// Prefer
input := strings.TrimSpace(expression)
cursor := 0
for cursor < len(input) {
    currentChar := rune(input[cursor])
    if unicode.IsDigit(currentChar) || currentChar == '.' {
        numberEnd := cursor
        for numberEnd < len(input) && (unicode.IsDigit(rune(input[numberEnd])) || input[numberEnd] == '.') {
            numberEnd++
        }
        tokens = append(tokens, input[cursor:numberEnd])
        cursor = numberEnd
        continue
    }
}
```

**Variable mapping**:

| Avoid | Prefer | Meaning |
|---|---|---|
| `s` | `input` | The trimmed expression string being scanned |
| `i` | `cursor` | Current scan position in `input` |
| `ch` | `currentChar` | The character at `cursor` |
| `j` | `numberEnd` | The exclusive end index of the number token being collected |

**Why**: With descriptive names the logic reads like a sentence:
*"advance `numberEnd` while the character at that position is a digit or dot,
then slice `input` from `cursor` to `numberEnd`."*
No mental mapping required.
