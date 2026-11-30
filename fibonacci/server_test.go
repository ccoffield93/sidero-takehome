package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFibonacciHandler(t *testing.T) {
	tests := []struct {
		name         string
		method       string
		target       string
		wantStatus   int
		wantSequence []uint64
		wantStrings  []string
		wantCount    int
		wantLast     uint64
		wantLastStr  string
		wantError    string
	}{
		{
			name:         "first Fibonacci number",
			method:       http.MethodGet,
			target:       "/fibonacci?n=1",
			wantStatus:   http.StatusOK,
			wantSequence: []uint64{0},
			wantStrings:  []string{"0"},
			wantCount:    1,
			wantLast:     0,
			wantLastStr:  "0",
		},
		{
			name:         "first five Fibonacci numbers",
			method:       http.MethodGet,
			target:       "/fibonacci?n=5",
			wantStatus:   http.StatusOK,
			wantSequence: []uint64{0, 1, 1, 2, 3},
			wantStrings:  []string{"0", "1", "1", "2", "3"},
			wantCount:    5,
			wantLast:     3,
			wantLastStr:  "3",
		},
		{
			name:       "largest supported sequence",
			method:     http.MethodGet,
			target:     "/fibonacci?n=94",
			wantStatus:  http.StatusOK,
			wantCount:   94,
			wantLast:    12200160415121876738,
			wantLastStr: "12200160415121876738",
		},
		{
			name:       "non-GET method",
			method:     http.MethodPut,
			target:     "/fibonacci?n=5",
			wantStatus: http.StatusMethodNotAllowed,
			wantError:  "method not allowed; use GET",
		},
		{
			name:       "missing number",
			method:     http.MethodGet,
			target:     "/fibonacci",
			wantStatus: http.StatusBadRequest,
			wantError:  "field 'n' is required and must be an integer",
		},
		{
			name:       "empty number",
			method:     http.MethodGet,
			target:     "/fibonacci?n=",
			wantStatus: http.StatusBadRequest,
			wantError:  "field 'n' must be an integer",
		},
		{
			name:       "non-integer number",
			method:     http.MethodGet,
			target:     "/fibonacci?n=1.5",
			wantStatus: http.StatusBadRequest,
			wantError:  "field 'n' must be an integer",
		},
		{
			name:       "index below range",
			method:     http.MethodGet,
			target:     "/fibonacci?n=0",
			wantStatus: http.StatusBadRequest,
			wantError:  "N must be at least 1 to retrieve a valid Fibonacci number",
		},
		{
			name:       "index above range",
			method:     http.MethodGet,
			target:     "/fibonacci?n=95",
			wantStatus: http.StatusBadRequest,
			wantError:  "The largest Fibonacci number that will fit in a uint64 is F(94)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.target, nil)
			recorder := httptest.NewRecorder()
			fibonacciHandler(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", recorder.Code, tt.wantStatus, recorder.Body.String())
			}
			if got := recorder.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want %q", got, "application/json")
			}

			if tt.wantError != "" {
				var got ErrorResponse
				if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
					t.Fatalf("decode error response: %v", err)
				}
				if got.Error != tt.wantError {
					t.Errorf("error = %q, want %q", got.Error, tt.wantError)
				}
				return
			}

			var got FibResponse
			if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
				t.Fatalf("decode Fibonacci response: %v", err)
			}
			if len(got.Result) != tt.wantCount {
				t.Fatalf("numeric sequence contains %d values, want %d", len(got.Result), tt.wantCount)
			}
			if len(got.ResultStr) != tt.wantCount {
				t.Fatalf("string sequence contains %d values, want %d", len(got.ResultStr), tt.wantCount)
			}
			for i, want := range tt.wantSequence {
				if got.Result[i] != want {
					t.Errorf("result[%d] = %d, want %d", i, got.Result[i], want)
				}
			}
			for i, want := range tt.wantStrings {
				if got.ResultStr[i] != want {
					t.Errorf("resultStr[%d] = %q, want %q", i, got.ResultStr[i], want)
				}
			}
			if got.Result[len(got.Result)-1] != tt.wantLast {
				t.Errorf("last result value = %d, want %d", got.Result[len(got.Result)-1], tt.wantLast)
			}
			if got.ResultStr[len(got.ResultStr)-1] != tt.wantLastStr {
				t.Errorf("last resultStr value = %q, want %q", got.ResultStr[len(got.ResultStr)-1], tt.wantLastStr)
			}
		})
	}
}
