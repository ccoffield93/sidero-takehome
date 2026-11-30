package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

func parsePort(args []string) (int, error) {
	flags := flag.NewFlagSet("fibonacci", flag.ContinueOnError)
	port := flags.Int("port", 8080, "port number for the HTTP server")
	if err := flags.Parse(args); err != nil {
		return 0, err
	}
	if *port < 1 || *port > 65535 {
		return 0, errors.New("port must be between 1 and 65535")
	}
	return *port, nil
}

func main() {
	port, err := parsePort(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/fibonacci", fibonacciHandler)
	addr := fmt.Sprintf(":%d", port)
	log.Printf("Server listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
