package domain_test

import (
	"errors"
	"testing"

	"calculator/domain"
)

// --- Concrete Operable tests ---

func TestStartOperable_Apply(t *testing.T) {
	startOperation := domain.StartOperable{}
	tests := []struct {
		name    string
		initial float64
		value   float64
		want    float64
	}{
		{"ignores initial, returns value", 99, 3, 3},
		{"zero value", 10, 0, 0},
		{"negative value", 5, -7, -7},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := startOperation.Apply(testCase.initial, testCase.value)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != testCase.want {
				t.Errorf("Apply = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestSumOperable_Apply(t *testing.T) {
	sumOperation := domain.SumOperable{}
	tests := []struct {
		name    string
		initial float64
		value   float64
		want    float64
	}{
		{"positive numbers", 10, 5, 15},
		{"adding zero", 10, 0, 10},
		{"negative value", 10, -3, 7},
		{"both zero", 0, 0, 0},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := sumOperation.Apply(testCase.initial, testCase.value)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != testCase.want {
				t.Errorf("Apply = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestSubtractOperable_Apply(t *testing.T) {
	subtractOperation := domain.SubtractOperable{}
	tests := []struct {
		name    string
		initial float64
		value   float64
		want    float64
	}{
		{"positive result", 10, 3, 7},
		{"negative result", 3, 10, -7},
		{"zero result", 5, 5, 0},
		{"subtracting zero", 7, 0, 7},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := subtractOperation.Apply(testCase.initial, testCase.value)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != testCase.want {
				t.Errorf("Apply = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestMultiplyOperable_Apply(t *testing.T) {
	multiplyOperation := domain.MultiplyOperable{}
	tests := []struct {
		name    string
		initial float64
		value   float64
		want    float64
	}{
		{"positive numbers", 3, 5, 15},
		{"multiply by zero", 10, 0, 0},
		{"multiply by one", 7, 1, 7},
		{"negative value", 4, -3, -12},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := multiplyOperation.Apply(testCase.initial, testCase.value)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != testCase.want {
				t.Errorf("Apply = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestDivisionOperable_Apply(t *testing.T) {
	divisionOperation := domain.DivisionOperable{}
	tests := []struct {
		name    string
		initial float64
		value   float64
		want    float64
		wantErr error
	}{
		{"happy path", 10, 2, 5, nil},
		{"divide by one", 7, 1, 7, nil},
		{"fractional result", 1, 4, 0.25, nil},
		{"division by zero", 10, 0, 0, domain.ErrDivisionByZero},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := divisionOperation.Apply(testCase.initial, testCase.value)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if err == nil && got != testCase.want {
				t.Errorf("Apply = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestExponentiateOperable_Apply(t *testing.T) {
	exponentiateOperation := domain.ExponentiateOperable{}
	tests := []struct {
		name    string
		initial float64
		value   float64
		want    float64
	}{
		{"2 to the power of 3", 2, 3, 8},
		{"any number to the power of 0", 5, 0, 1},
		{"0 to any positive power", 0, 5, 0},
		{"square root via 0.5 exponent", 4, 0.5, 2},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := exponentiateOperation.Apply(testCase.initial, testCase.value)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != testCase.want {
				t.Errorf("Apply = %v, want %v", got, testCase.want)
			}
		})
	}
}

// --- Operation construction and Apply tests ---

func TestNewOperation_UnsupportedSymbol(t *testing.T) {
	_, err := domain.NewOperation("&", 5)
	if !errors.Is(err, domain.ErrUnknownSymbol) {
		t.Fatalf("err = %v, want ErrUnknownSymbol", err)
	}
}

func TestOperation_Apply(t *testing.T) {
	tests := []struct {
		name      string
		operation domain.Operation
		initial   float64
		want      float64
		wantErr   error
	}{
		{
			name:      "start operation always returns its value",
			operation: domain.NewStartOperation(7),
			initial:   99,
			want:      7,
		},
		{
			name: "sum operation",
			operation: func() domain.Operation {
				operation, _ := domain.NewOperation("+", 3)
				return operation
			}(),
			initial: 10,
			want:    13,
		},
		{
			name: "division by zero propagates error",
			operation: func() domain.Operation {
				operation, _ := domain.NewOperation("/", 0)
				return operation
			}(),
			initial: 10,
			wantErr: domain.ErrDivisionByZero,
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := testCase.operation.Apply(testCase.initial)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if err == nil && got != testCase.want {
				t.Errorf("Apply = %v, want %v", got, testCase.want)
			}
		})
	}
}

// --- Priority and Symbol accessors ---

func TestOperable_PriorityAndSymbol(t *testing.T) {
	tests := []struct {
		name         string
		operable     domain.Operable
		wantSymbol   string
		wantPriority domain.Priority
	}{
		{"start", domain.StartOperable{}, "", domain.PriorityStart},
		{"sum", domain.SumOperable{}, "+", domain.PriorityLow},
		{"subtract", domain.SubtractOperable{}, "-", domain.PriorityLow},
		{"multiply", domain.MultiplyOperable{}, "*", domain.PriorityHigh},
		{"division", domain.DivisionOperable{}, "/", domain.PriorityHigh},
		{"exponentiate", domain.ExponentiateOperable{}, "^", domain.PriorityHigh},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.operable.Symbol(); got != testCase.wantSymbol {
				t.Errorf("Symbol = %q, want %q", got, testCase.wantSymbol)
			}
			if got := testCase.operable.Priority(); got != testCase.wantPriority {
				t.Errorf("Priority = %v, want %v", got, testCase.wantPriority)
			}
		})
	}
}
