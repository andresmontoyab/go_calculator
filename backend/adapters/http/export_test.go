package httphandler

import "calculator/domain"

// ExportedTranslate exposes expressionToOperationTranslator for black-box tests
// in package httphandler_test. This file is compiled only during testing.
func ExportedTranslate(expression string) ([]domain.Operation, error) {
	return expressionToOperationTranslator(expression)
}
