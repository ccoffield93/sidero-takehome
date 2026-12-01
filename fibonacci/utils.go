package main

import (
	"errors"
	"flag"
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
