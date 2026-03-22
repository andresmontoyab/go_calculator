package domain

import (
	"fmt"
	"math"
)

// Priority defines the execution order of operations.
// Lower values execute first (Start=0 is always first, High=1 before Low=2).
type Priority int

const (
	PriorityStart Priority = 0
	PriorityHigh  Priority = 1 // * and /
	PriorityLow   Priority = 2 // + and -
)

// Operable is the strategy contract for a mathematical operation.
// Apply receives the accumulated result so far and this operation's value,
// and returns the new accumulated result.
type Operable interface {
	Apply(initial, value float64) (float64, error)
	Symbol() string
	Priority() Priority
}

// Operation pairs a numeric value with its mathematical behaviour.
// All business-rule validation (e.g. division by zero) lives inside
// the concrete Operable, keeping Operation itself free of conditionals.
type Operation struct {
	value    float64
	operable Operable
}

// NewStartOperation returns the base operation that seeds the calculation.
// It always returns value unchanged, regardless of initial.
func NewStartOperation(value float64) Operation {
	return Operation{value: value, operable: StartOperable{}}
}

// NewOperation creates an Operation for a given operator symbol (+, -, *, /).
// Returns ErrUnknownSymbol if the symbol is not supported.
func NewOperation(symbol string, value float64) (Operation, error) {
	strategy, err := operableFromSymbol(symbol)
	if err != nil {
		return Operation{}, err
	}
	return Operation{value: value, operable: strategy}, nil
}

// Apply applies this operation to the accumulated result so far.
func (o Operation) Apply(initial float64) (float64, error) {
	return o.operable.Apply(initial, o.value)
}

// Priority returns the execution priority of this operation.
func (o Operation) Priority() Priority {
	return o.operable.Priority()
}

// Symbol returns the operator symbol for this operation.
func (o Operation) Symbol() string {
	return o.operable.Symbol()
}

// Value returns the numeric operand carried by this operation.
func (o Operation) Value() float64 {
	return o.value
}

func operableFromSymbol(symbol string) (Operable, error) {
	switch symbol {
	case "+":
		return SumOperable{}, nil
	case "-":
		return SubtractOperable{}, nil
	case "*":
		return MultiplyOperable{}, nil
	case "/":
		return DivisionOperable{}, nil
	case "^":
		return ExponentiateOperable{}, nil
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnknownSymbol, symbol)
	}
}

// --- Concrete Operable implementations ---

// StartOperable is the base operation: it returns value as-is, ignoring initial.
type StartOperable struct{}

func (StartOperable) Apply(initial, value float64) (float64, error) { return value, nil }
func (StartOperable) Symbol() string                                 { return "" }
func (StartOperable) Priority() Priority                             { return PriorityStart }

// SumOperable adds value to the accumulated result.
type SumOperable struct{}

func (SumOperable) Apply(initial, value float64) (float64, error) { return initial + value, nil }
func (SumOperable) Symbol() string                                 { return "+" }
func (SumOperable) Priority() Priority                             { return PriorityLow }

// SubtractOperable subtracts value from the accumulated result.
type SubtractOperable struct{}

func (SubtractOperable) Apply(initial, value float64) (float64, error) {
	return initial - value, nil
}
func (SubtractOperable) Symbol() string   { return "-" }
func (SubtractOperable) Priority() Priority { return PriorityLow }

// MultiplyOperable multiplies the accumulated result by value.
type MultiplyOperable struct{}

func (MultiplyOperable) Apply(initial, value float64) (float64, error) {
	return initial * value, nil
}
func (MultiplyOperable) Symbol() string   { return "*" }
func (MultiplyOperable) Priority() Priority { return PriorityHigh }

// DivisionOperable divides the accumulated result by value.
// Returns ErrDivisionByZero if value is 0 — self-validating per the domain contract.
type DivisionOperable struct{}

func (DivisionOperable) Apply(initial, value float64) (float64, error) {
	if value == 0 {
		return 0, ErrDivisionByZero
	}
	return initial / value, nil
}
func (DivisionOperable) Symbol() string     { return "/" }
func (DivisionOperable) Priority() Priority { return PriorityHigh }

// ExponentiateOperable raises the accumulated result to the power of value.
type ExponentiateOperable struct{}

func (ExponentiateOperable) Apply(initial, value float64) (float64, error) {
	return math.Pow(initial, value), nil
}
func (ExponentiateOperable) Symbol() string     { return "^" }
func (ExponentiateOperable) Priority() Priority { return PriorityHigh }
