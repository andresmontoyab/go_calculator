package httphandler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"calculator/application"
	"calculator/domain"
	httphandler "calculator/adapters/http"
)

func TestCalculateHandler(t *testing.T) {
	calculateUseCase := application.CalculateUseCase{}
	handler := httphandler.CalculateHandler(calculateUseCase)

	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
		wantResult float64
		checkBody  bool
	}{
		{
			name:       "simple addition 1+2",
			body:       `{"expression":"1+2"}`,
			wantStatus: http.StatusOK,
			wantResult: 3,
			checkBody:  true,
		},
		{
			// 0+1+2+3*4*6 = 0+1+2+72 = 75
			name:       "complex expression with spaces",
			body:       `{"expression":"0+1+ 2 + 3 * 4 * 6"}`,
			wantStatus: http.StatusOK,
			wantResult: 75,
			checkBody:  true,
		},
		{
			// 1+2+3*5*6 = 1+2+90 = 93
			name:       "expression from requirements example",
			body:       `{"expression":"1 + 2 + 3 * 5 * 6"}`,
			wantStatus: http.StatusOK,
			wantResult: 93,
			checkBody:  true,
		},
		{
			name:       "division",
			body:       `{"expression":"10 / 2"}`,
			wantStatus: http.StatusOK,
			wantResult: 5,
			checkBody:  true,
		},
		{
			name:       "subtraction",
			body:       `{"expression":"10 - 3"}`,
			wantStatus: http.StatusOK,
			wantResult: 7,
			checkBody:  true,
		},
		{
			name:       "exponentiation 2^3",
			body:       `{"expression":"2 ^ 3"}`,
			wantStatus: http.StatusOK,
			wantResult: 8,
			checkBody:  true,
		},
		{
			name:       "division by zero returns 422",
			body:       `{"expression":"5 / 0"}`,
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "unsupported symbol returns 400",
			body:       `{"expression":"1 & 2"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty expression returns 400",
			body:       `{"expression":""}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "malformed JSON returns 400",
			body:       `not json`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "GET returns 405",
			method:     http.MethodGet,
			body:       `{"expression":"1+2"}`,
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "PUT returns 405",
			method:     http.MethodPut,
			body:       `{"expression":"1+2"}`,
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			method := testCase.method
			if method == "" {
				method = http.MethodPost
			}
			req := httptest.NewRequest(method, "/calculate", strings.NewReader(testCase.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			handler(rec, req)

			if rec.Code != testCase.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, testCase.wantStatus, rec.Body.String())
			}

			if testCase.checkBody {
				var resp struct {
					Result float64 `json:"result"`
				}
				if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if resp.Result != testCase.wantResult {
					t.Errorf("result = %v, want %v", resp.Result, testCase.wantResult)
				}
			}
		})
	}
}

// TestCalculateHandler_DomainErrorPropagation verifies that ErrDivisionByZero
// specifically maps to 422 (not 500), confirming the error translation contract.
func TestCalculateHandler_DomainErrorPropagation(t *testing.T) {
	calculateUseCase := application.CalculateUseCase{}
	handler := httphandler.CalculateHandler(calculateUseCase)

	req := httptest.NewRequest(http.MethodPost, "/calculate", strings.NewReader(`{"expression":"10/0"}`))
	rec := httptest.NewRecorder()
	handler(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "division by zero") {
		t.Errorf("body %q does not contain 'division by zero'", body)
	}
	_ = domain.ErrDivisionByZero // ensure domain package is imported; error flows through adapter
}
