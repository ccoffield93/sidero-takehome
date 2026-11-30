package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFibonacciHandler(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
		wantResult uint64
		wantError  string
	}{
		{
			name:       "first Fibonacci number",
			method:     http.MethodPost,
			body:       `{"n":1}`,
			wantStatus: http.StatusOK,
			wantResult: 0,
		},
		{
			name:       "calculated Fibonacci number",
			method:     http.MethodPost,
			body:       `{"n":5}`,
			wantStatus: http.StatusOK,
			wantResult: 3,
		},
		{
			name:       "largest Fibonacci number",
			method:     http.MethodPost,
			body:       `{"n":94}`,
			wantStatus: http.StatusOK,
			wantResult: 12200160415121876738,
		},
		{
			name:       "non-POST method",
			method:     http.MethodGet,
			body:       `{}`,
			wantStatus: http.StatusMethodNotAllowed,
			wantError:  "method not allowed; use POST",
		},
		{
			name:       "malformed JSON",
			method:     http.MethodPost,
			body:       `{"n":`,
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid JSON payload",
		},
		{
			name:       "unknown field",
			method:     http.MethodPost,
			body:       `{"n":5,"extra":true}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid JSON payload",
		},
		{
			name:       "missing number",
			method:     http.MethodPost,
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "field 'n' is required and must be an integer",
		},
		{
			name:       "null number",
			method:     http.MethodPost,
			body:       `{"n":null}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "field 'n' is required and must be an integer",
		},
		{
			name:       "non-integer number",
			method:     http.MethodPost,
			body:       `{"n":1.5}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid JSON payload",
		},
		{
			name:       "index below range",
			method:     http.MethodPost,
			body:       `{"n":0}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "N must be at least 1 to retrieve a valid Fibonacci number",
		},
		{
			name:       "index above range",
			method:     http.MethodPost,
			body:       `{"n":95}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "The largest Fibonacci number that will fit in a uint64 is F(94)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, "/fibonacci", strings.NewReader(tt.body))
			response := httptest.NewRecorder()
			fibonacciHandler(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, tt.wantStatus, response.Body.String())
			}
			if got := response.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want %q", got, "application/json")
			}

			if tt.wantError != "" {
				var got ErrorResponse
				if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
					t.Fatalf("decode error response: %v", err)
				}
				if got.Error != tt.wantError {
					t.Errorf("error = %q, want %q", got.Error, tt.wantError)
				}
				return
			}

			var got FibResponse
			if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
				t.Fatalf("decode Fibonacci response: %v", err)
			}
			if got.Result != tt.wantResult {
				t.Errorf("result = %d, want %d", got.Result, tt.wantResult)
			}
		})
	}
}
