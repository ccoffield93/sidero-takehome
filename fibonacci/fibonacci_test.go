package main

import (
	"testing"
)

func TestGetFibonacci(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want uint64
	}{
		{name: "first number", n: 1, want: 0},
		{name: "second number", n: 2, want: 1},
		{name: "third number", n: 3, want: 1},
		{name: "fifth number", n: 5, want: 3},
		{name: "tenth number", n: 10, want: 34},
		{name: "largest supported number", n: 94, want: 12200160415121876738},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initFibonacci()

			got, err := getFibonacci(tt.n)
			if err != nil {
				t.Fatalf("getFibonacci(%d) returned an unexpected error: %v", tt.n, err)
			}
			if got != tt.want {
				t.Errorf("getFibonacci(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}

func TestGetFibonacciRejectsInvalidIndex(t *testing.T) {
	tests := []struct {
		name    string
		n       int
		wantErr string
	}{
		{
			name:    "zero",
			n:       0,
			wantErr: "N must be at least 1 to retrieve a valid Fibonacci number",
		},
		{
			name:    "negative",
			n:       -1,
			wantErr: "N must be at least 1 to retrieve a valid Fibonacci number",
		},
		{
			name:    "above uint64 limit",
			n:       95,
			wantErr: "The largest Fibonacci number that will fit in a uint64 is F(94)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initFibonacci()

			got, err := getFibonacci(tt.n)
			if err == nil {
				t.Fatalf("getFibonacci(%d) returned no error", tt.n)
			}
			if err.Error() != tt.wantErr {
				t.Errorf("getFibonacci(%d) error = %q, want %q", tt.n, err.Error(), tt.wantErr)
			}
			if got != 0 {
				t.Errorf("getFibonacci(%d) = %d on error, want 0", tt.n, got)
			}
		})
	}
}

func TestInitFibonacci(t *testing.T) {
	initFibonacci()

	if got := fibonacciMap[1]; got != 0 {
		t.Errorf("fibonacciMap[1] = %d, want 0", got)
	}
	if got := fibonacciMap[2]; got != 1 {
		t.Errorf("fibonacciMap[2] = %d, want 1", got)
	}
	if len(fibonacciMap) != 2 {
		t.Errorf("len(fibonacciMap) = %d, want 2", len(fibonacciMap))
	}
}

func TestGetFibonacciCachesCalculatedValues(t *testing.T) {
	initFibonacci()

	got, err := getFibonacci(10)
	if err != nil {
		t.Fatalf("getFibonacci(10) returned an unexpected error: %v", err)
	}
	if got != 34 {
		t.Fatalf("getFibonacci(10) = %d, want 34", got)
	}

	for n := 3; n <= 10; n++ {
		if _, ok := fibonacciMap[n]; !ok {
			t.Errorf("calculated value for Fibonacci index %d was not cached", n)
		}
	}

	fibonacciMap[10] = 999
	got, err = getFibonacci(10)
	if err != nil {
		t.Fatalf("cached getFibonacci(10) returned an unexpected error: %v", err)
	}
	if got != 999 {
		t.Errorf("cached getFibonacci(10) = %d, want 999", got)
	}
}

func TestParsePort(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    int
		wantErr bool
	}{
		{name: "default port", want: 8080},
		{name: "custom port", args: []string{"--port", "9090"}, want: 9090},
		{name: "port one", args: []string{"--port", "1"}, want: 1},
		{name: "port 65535", args: []string{"--port", "65535"}, want: 65535},
		{name: "zero port", args: []string{"--port", "0"}, wantErr: true},
		{name: "port above range", args: []string{"--port", "65536"}, wantErr: true},
		{name: "invalid port", args: []string{"--port", "abc"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePort(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parsePort(%v) returned no error", tt.args)
				}
				return
			}
			if err != nil {
				t.Fatalf("parsePort(%v) returned an unexpected error: %v", tt.args, err)
			}
			if got != tt.want {
				t.Errorf("parsePort(%v) = %d, want %d", tt.args, got, tt.want)
			}
		})
	}
}
