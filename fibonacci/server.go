package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type FibResponse struct {
	// Return number and string format:
	// json uint64 loses precision for large numbers
	// (> 2^53 - 1) which is all Fibonacci numbers after F(78).
	// NOTE: Problem statement only asked for the sequence,
	// but I added the string representation to avoid precision
	// loss in JSON. We could limit it to just Result,
	// but we will have to cap the sequence at N=78 to avoid precision loss in JSON.
	Result    []uint64 `json:"result"`
	ResultStr []string `json:"resultStr"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// Handler function for /fibonacci endpoint. It handles GET requests and
// returns the Fibonacci sequence up to the nth number.
func fibonacciHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Only allow GET requests for this endpoint.
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Error: "method not allowed; use GET"})
		return
	}

	// Parse the 'n' query parameter from the URL. It is required and must be an integer.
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

	// Validate the requested n before using it as a slice capacity.
	// This will also calculate and store the values up to N,
	// if they are not already in the map.
	if _, err := getFibonacci(n); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}

	// build the Fibonacci sequence up to n and return it in the response.
	// If any value fails to be calculated, return an error response.
	sequence := make([]uint64, n)
	sequenceStrings := make([]string, n)
	for i := range sequence {
		sequence[i], err = getFibonacci(i + 1) // fibonacciMap is 1-indexed
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}
		sequenceStrings[i] = strconv.FormatUint(sequence[i], 10)
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(FibResponse{Result: sequence, ResultStr: sequenceStrings})
}
