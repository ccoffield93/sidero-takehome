package main

import (
	"encoding/json"
	"net/http"
)

type FibRequest struct {
	// using a pointer distinguishes between a missing "n" field (nil)
	// and an explicit "n": 0 (0), so 0 is handled properly rather than
	// rejected as missing.
	N *int `json:"n"`
}

type FibResponse struct {
	// Marshals as, for ex {"result": "18446744073709551615"}
	// this is because json uint64 loses precision for large numbers
	// (> 2^53 - 1)
	Result uint64 `json:"result,string"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func fibonacciHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Error: "method not allowed; use POST"})
		return
	}

	var req FibRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid JSON payload"})
		return
	}

	if req.N == nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Error: "field 'n' is required and must be an integer"})
		return
	}

	// retrieve (or calculate) the Fibonacci number for the given index
	fib, err := getFibonacci(*req.N)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}

	resp := FibResponse{Result: fib}
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
