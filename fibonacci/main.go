package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// port number should be configurable via command line argument, defaulting to 8080
	port, err := parsePort(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}

	// register the Fibonacci handler for the /fibonacci endpoint
	http.HandleFunc("/fibonacci", fibonacciHandler)

	// start the HTTP server on the specified port
	addr := fmt.Sprintf(":%d", port)
	log.Printf("Server listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
