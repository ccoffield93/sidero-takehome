package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type FibResponse struct {
	// Return number and string format:
	// json uint64 loses precision for large numbers
	// (> 2^53 - 1) but assignment wanted number result
	Result    []uint64 `json:"result"`
	ResultStr []string `json:"resultStr"`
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

	// Validate the requested length before using it as a slice capacity.
	if _, err := getFibonacci(n); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}

	sequence := make([]uint64, n)
	sequenceStrings := make([]string, n)
	for i := range sequence {
		sequence[i], err = getFibonacci(i + 1)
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
