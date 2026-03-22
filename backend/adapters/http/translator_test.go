package httphandler_test

import (
	"errors"
	"testing"

	httphandler "calculator/adapters/http"
)

func TestExpressionToOperationTranslator(t *testing.T) {
	tests := []struct {
		name        string
		expression  string
		wantValues  []float64 // expected Operation.Value() in order
		wantSymbols []string  // expected Operation.Symbol() in order
		wantErr     bool
		wantErrIs   error
	}{
		{
			name:        "simple addition: 1+2",
			expression:  "1+2",
			wantValues:  []float64{1, 2},
			wantSymbols: []string{"", "+"},
		},
		{
			name:        "with spaces: 1 + 2",
			expression:  "1 + 2",
			wantValues:  []float64{1, 2},
			wantSymbols: []string{"", "+"},
		},
		{
			name: "mixed priority: 1 + 2 + 3 * 5 * 6",
			// Expected order: Start(3), Mul(5), Mul(6), Sum(1 or 2), Sum(2 or 1)
			// Values that MUST appear: 3 first (start), then 5 and 6 (mul), then 1 and 2 (sum).
			expression:  "1 + 2 + 3 * 5 * 6",
			wantValues:  []float64{3, 5, 6, 1, 2},
			wantSymbols: []string{"", "*", "*", "+", "+"},
		},
		{
			name:        "single number",
			expression:  "42",
			wantValues:  []float64{42},
			wantSymbols: []string{""},
		},
		{
			name:        "only multiplications: 2 * 3 * 4",
			expression:  "2 * 3 * 4",
			wantValues:  []float64{2, 3, 4},
			wantSymbols: []string{"", "*", "*"},
		},
		{
			name:        "subtraction: 10 - 3",
			expression:  "10 - 3",
			wantValues:  []float64{10, 3},
			wantSymbols: []string{"", "-"},
		},
		{
			name:        "division: 10 / 2",
			expression:  "10 / 2",
			wantValues:  []float64{10, 2},
			wantSymbols: []string{"", "/"},
		},
		{
			name:        "exponentiation: 2^3",
			expression:  "2^3",
			wantValues:  []float64{2, 3},
			wantSymbols: []string{"", "^"},
		},
		{
			name:        "exponentiation with addition: 1 + 2 ^ 3",
			expression:  "1 + 2 ^ 3",
			wantValues:  []float64{2, 3, 1},
			wantSymbols: []string{"", "^", "+"},
		},
		{
			name:       "unsupported symbol & returns error",
			expression: "1 & 2",
			wantErr:    true,
		},
		{
			name:       "empty expression returns error",
			expression: "",
			wantErr:    true,
		},
		{
			name:       "trailing operator returns error",
			expression: "1 + 2 +",
			wantErr:    true,
		},
		{
			name:       "consecutive operators returns error",
			expression: "1 + + 2",
			wantErr:    true,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			operations, err := httphandler.ExportedTranslate(testCase.expression)

			if testCase.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if testCase.wantErrIs != nil && !errors.Is(err, testCase.wantErrIs) {
					t.Fatalf("err = %v, want %v", err, testCase.wantErrIs)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(operations) != len(testCase.wantValues) {
				t.Fatalf("len(ops) = %d, want %d", len(operations), len(testCase.wantValues))
			}

			for i, operation := range operations {
				if operation.Value() != testCase.wantValues[i] {
					t.Errorf("ops[%d].Value = %v, want %v", i, operation.Value(), testCase.wantValues[i])
				}
				if operation.Symbol() != testCase.wantSymbols[i] {
					t.Errorf("ops[%d].Symbol = %q, want %q", i, operation.Symbol(), testCase.wantSymbols[i])
				}
			}
		})
	}
}

// TestTranslatorResultExecutesToCorrectValue verifies the end-to-end
// calculation result when the translated operations are applied in sequence.
// This is an integration-style test within the adapter package.
func TestTranslatorResultExecutesToCorrectValue(t *testing.T) {
	tests := []struct {
		expression string
		want       float64
	}{
		{"1+2", 3},
		{"0+1+2+3*4*6", 75},       // 3*4*6=72, +0+1+2 = 75
		{"1 + 2 + 3 * 5 * 6", 93}, // 3*5*6=90, +1+2 = 93
		{"2 * 3 / 1 + 2", 8},
		{"10 / 2", 5},
		{"5 - 3", 2},
		{"42", 42},
		{"2 ^ 3", 8},
		{"1 + 2 ^ 3", 9},   // 2^3=8, +1 = 9
		{"2 ^ 3 + 1", 9},   // 2^3=8, +1 = 9
	}

	for _, testCase := range tests {
		t.Run(testCase.expression, func(t *testing.T) {
			operations, err := httphandler.ExportedTranslate(testCase.expression)
			if err != nil {
				t.Fatalf("translate error: %v", err)
			}

			accumulated := 0.0
			for _, operation := range operations {
				accumulated, err = operation.Apply(accumulated)
				if err != nil {
					t.Fatalf("apply error: %v", err)
				}
			}

			if accumulated != testCase.want {
				t.Errorf("result = %v, want %v", accumulated, testCase.want)
			}
		})
	}
}
