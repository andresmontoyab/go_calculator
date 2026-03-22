package application_test

import (
	"errors"
	"testing"

	"calculator/application"
	"calculator/domain"
)

func TestCalculateUseCase_Execute(t *testing.T) {
	calculateUseCase := application.CalculateUseCase{}

	multiplyOperation := func(operandValue float64) domain.Operation {
		operation, _ := domain.NewOperation("*", operandValue)
		return operation
	}
	addOperation := func(operandValue float64) domain.Operation {
		operation, _ := domain.NewOperation("+", operandValue)
		return operation
	}
	divideOperation := func(operandValue float64) domain.Operation {
		operation, _ := domain.NewOperation("/", operandValue)
		return operation
	}

	tests := []struct {
		name       string
		operations []domain.Operation
		want       float64
		wantErr    error
	}{
		{
			// "1+2" → Start(1), Sum(2) → 3
			name:       "simple addition",
			operations: []domain.Operation{domain.NewStartOperation(1), addOperation(2)},
			want:       3,
		},
		{
			// "1 + 2 + 3 * 5 * 6" → Start(3), Mul(5), Mul(6), Sum(2), Sum(1) → 93
			name: "mixed priority: multiply before add",
			operations: []domain.Operation{
				domain.NewStartOperation(3),
				multiplyOperation(5),
				multiplyOperation(6),
				addOperation(2),
				addOperation(1),
			},
			want: 93,
		},
		{
			// Single value
			name:       "single operation",
			operations: []domain.Operation{domain.NewStartOperation(42)},
			want:       42,
		},
		{
			// Division by zero stops the chain
			name: "division by zero stops execution",
			operations: []domain.Operation{
				domain.NewStartOperation(10),
				divideOperation(0),
				addOperation(99), // must not be reached
			},
			wantErr: domain.ErrDivisionByZero,
		},
		{
			// Division by zero stops the chain and returns the domain sentinel
			name: "division by zero: sentinel passes through",
			operations: []domain.Operation{
				domain.NewStartOperation(5),
				divideOperation(0),
			},
			wantErr: domain.ErrDivisionByZero,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			result, err := calculateUseCase.Execute(application.CalculateCommand{Operations: testCase.operations})

			if testCase.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if !errors.Is(err, testCase.wantErr) {
					t.Fatalf("err = %v, want %v", err, testCase.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Value != testCase.want {
				t.Errorf("Value = %v, want %v", result.Value, testCase.want)
			}
		})
	}
}

func TestCalculateUseCase_Execute_EmptyOperations(t *testing.T) {
	calculateUseCase := application.CalculateUseCase{}
	_, err := calculateUseCase.Execute(application.CalculateCommand{Operations: []domain.Operation{}})
	if err == nil {
		t.Fatal("expected error for empty operations, got nil")
	}
}
