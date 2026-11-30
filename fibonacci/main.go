package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/fibonacci", fibonacciHandler)

	addr := ":8080"
	log.Printf("Server listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
