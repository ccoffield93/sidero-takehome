package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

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

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Error: "method not allowed; use GET"})
		return
	}

	nValues, exists := r.URL.Query()["n"]
	if !exists || len(nValues) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Error: "field 'n' is required and must be an integer"})
		return
	}

	n, err := strconv.Atoi(nValues[0])
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Error: "field 'n' must be an integer"})
		return
	}

	// retrieve (or calculate) the Fibonacci number for the given index
	fib, err := getFibonacci(n)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}

	resp := FibResponse{Result: fib}
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
