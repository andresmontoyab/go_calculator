package application

import (
	"errors"

	"calculator/domain"
)

// CalculateCommand is the input to CalculateUseCase.
// Operations must be pre-sorted by the caller (translator) so that
// higher-priority operations appear first.
type CalculateCommand struct {
	Operations []domain.Operation
}

// CalculateResult is the output of CalculateUseCase.
type CalculateResult struct {
	Value float64
}

// CalculateUseCase orchestrates a list of ordered Operations, threading
// the accumulated result through each one in sequence.
type CalculateUseCase struct{}

// Execute applies each operation in order, carrying the result from one
// to the next. Stops and returns immediately if any operation fails.
// Returns ErrNoOperations if the list is empty.
func (useCase CalculateUseCase) Execute(cmd CalculateCommand) (CalculateResult, error) {
	if len(cmd.Operations) == 0 {
		return CalculateResult{}, errors.New("calculate: no operations provided")
	}

	accumulated := 0.0
	for _, operation := range cmd.Operations {
		result, err := operation.Apply(accumulated)
		if err != nil {
			return CalculateResult{}, err // domain errors pass through unchanged
		}
		accumulated = result
	}

	return CalculateResult{Value: accumulated}, nil
}
