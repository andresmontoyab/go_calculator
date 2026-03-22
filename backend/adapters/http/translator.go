package httphandler

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"calculator/domain"
)

// expressionToOperationTranslator converts a mathematical expression string
// into an ordered slice of domain.Operation values ready for the use case.
//
// Operator precedence (* and / before + and -) is enforced by placing all
// high-priority operations before low-priority ones in the returned slice.
// Within the same priority tier, relative order from the expression is preserved.
//
// The first element is always a StartOperation whose value seeds the chain.
// For expressions containing * or /, the seed is the left operand of the
// first high-priority operator found.
//
// Returns an error if:
//   - the expression contains an unsupported symbol
//   - the expression is empty or structurally invalid (e.g. "1 + + 2")
func expressionToOperationTranslator(expression string) ([]domain.Operation, error) {
	pairs, err := parsePairs(expression)
	if err != nil {
		return nil, err
	}

	// Find the index of the pair that becomes the Start.
	// If there are high-priority ops, the pair immediately before the first one
	// is promoted to Start (its original operator is discarded).
	// If there are no high-priority ops, the first pair (which always has symbol "")
	// is the Start.
	startIdx := 0
	for i, pair := range pairs {
		if pair.symbol == "*" || pair.symbol == "/" || pair.symbol == "^" {
			startIdx = i - 1 // always >= 0: the first pair has symbol ""
			break
		}
	}

	startValue := pairs[startIdx].value
	ops := []domain.Operation{domain.NewStartOperation(startValue)}

	// Append high-priority ops first (in expression order).
	for _, pair := range pairs {
		if pair.symbol == "*" || pair.symbol == "/" || pair.symbol == "^" {
			op, err := domain.NewOperation(pair.symbol, pair.value)
			if err != nil {
				return nil, err
			}
			ops = append(ops, op)
		}
	}

	// Append low-priority ops next (in expression order), skipping the promoted start.
	for i, pair := range pairs {
		if i == startIdx {
			continue
		}
		if pair.symbol == "*" || pair.symbol == "/" || pair.symbol == "^" {
			continue
		}
		// Pairs with symbol "" were not the first pair (startIdx=0 is skipped above),
		// so they represent a bare number that should be added to the accumulated result.
		symbol := pair.symbol
		if symbol == "" {
			symbol = "+"
		}
		op, err := domain.NewOperation(symbol, pair.value)
		if err != nil {
			return nil, err
		}
		ops = append(ops, op)
	}

	return ops, nil
}

// pair holds the operator symbol that precedes a numeric value in the expression.
// The very first number has symbol "" (no preceding operator).
type pair struct {
	symbol string
	value  float64
}

// parsePairs tokenizes expression and builds an ordered slice of (symbol, value) pairs.
// Validates structure: must be number (op number)*.
func parsePairs(expression string) ([]pair, error) {
	tokens, err := tokenize(expression)
	if err != nil {
		return nil, err
	}
	if len(tokens) == 0 {
		return nil, fmt.Errorf("expression is empty")
	}

	var pairs []pair
	expectNumber := true
	currentSymbol := ""

	for _, token := range tokens {
		if expectNumber {
			val, err := strconv.ParseFloat(token, 64)
			if err != nil {
				return nil, fmt.Errorf("expected a number, got %q", token)
			}
			pairs = append(pairs, pair{symbol: currentSymbol, value: val})
			currentSymbol = ""
			expectNumber = false
		} else {
			if isOperator(token) {
				currentSymbol = token
				expectNumber = true
			} else {
				return nil, fmt.Errorf("expected an operator, got %q", token)
			}
		}
	}

	if expectNumber {
		return nil, fmt.Errorf("expression ends with an operator")
	}

	return pairs, nil
}

// tokenize splits expression into a sequence of number strings and operator strings.
// Whitespace is ignored. Returns an error if an unsupported character is encountered.
func tokenize(expression string) ([]string, error) {
	var tokens []string
	input := strings.TrimSpace(expression)
	cursor := 0
	for cursor < len(input) {
		currentChar := rune(input[cursor])

		if unicode.IsSpace(currentChar) {
			cursor++
			continue
		}

		if unicode.IsDigit(currentChar) || currentChar == '.' {
			numberEnd := cursor
			for numberEnd < len(input) && (unicode.IsDigit(rune(input[numberEnd])) || input[numberEnd] == '.') {
				numberEnd++
			}
			tokens = append(tokens, input[cursor:numberEnd])
			cursor = numberEnd
			continue
		}

		if isOperator(string(currentChar)) {
			tokens = append(tokens, string(currentChar))
			cursor++
			continue
		}

		return nil, fmt.Errorf("unsupported symbol %q in expression", string(currentChar))
	}
	return tokens, nil
}

func isOperator(symbol string) bool {
	return symbol == "+" || symbol == "-" || symbol == "*" || symbol == "/" || symbol == "^"
}
