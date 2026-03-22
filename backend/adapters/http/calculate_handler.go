package httphandler

import (
	"encoding/json"
	"errors"
	"net/http"

	"calculator/application"
	"calculator/domain"
)

type calculateRequest struct {
	Expression string `json:"expression"`
}

type calculateResponse struct {
	Result float64 `json:"result"`
}

// CalculateHandler returns an http.HandlerFunc for POST /calculate.
// It translates the raw expression string into domain Operations (adapter concern),
// delegates to the use case for orchestration, and maps errors to HTTP status codes.
func CalculateHandler(useCase application.CalculateUseCase) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, request *http.Request) {
		// 0. Enforce method
		if request.Method != http.MethodPost {
			http.Error(responseWriter, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// 1. Parse
		var req calculateRequest
		if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
			http.Error(responseWriter, "invalid request body", http.StatusBadRequest)
			return
		}

		// 2. Translate expression → Operations (adapter responsibility)
		ops, err := expressionToOperationTranslator(req.Expression)
		if err != nil {
			http.Error(responseWriter, "invalid expression: "+err.Error(), http.StatusBadRequest)
			return
		}

		// 3. Execute use case
		result, err := useCase.Execute(application.CalculateCommand{Operations: ops})
		if err != nil {
			switch {
			case errors.Is(err, domain.ErrDivisionByZero):
				http.Error(responseWriter, "division by zero", http.StatusUnprocessableEntity)
			default:
				http.Error(responseWriter, "internal server error", http.StatusInternalServerError)
			}
			return
		}

		// 4. Respond
		responseWriter.Header().Set("Content-Type", "application/json")
		json.NewEncoder(responseWriter).Encode(calculateResponse{Result: result.Value})
	}
}
