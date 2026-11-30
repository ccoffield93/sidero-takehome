package main

import (
	"encoding/json"
	"net/http"
)

type FibRequest struct {
	N *int `json:"n"`
}

type FibResponse struct {
	Result int `json:"result"`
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

	resp := FibResponse{Result: *req.N + 1}
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
