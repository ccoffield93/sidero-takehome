package main

import "errors"

var fibonacciMap map[int]uint64

// run init automatically before main()
func init() {
	fibonacciMap = make(map[int]uint64)
	fibonacciMap[1] = 0
	fibonacciMap[2] = 1
}

// Use one-indexing. From the problem statement:
// I.e. given n = 5, appropriate output would represent the sequence as a
// JSON document: [0, 1, 1, 2, 3] .
func getFibonacci(n int) (uint64, error) {
	// The highest Fibonacci number that fits inside an unsigned 64-bit
	// integer (uint64) is 12,200,160,415,121,876,738 F(94) using 1-based indexing
	if n < 1 {
		return 0, errors.New("N must be at least 1 to retrieve a valid Fibonacci number")
	} else if n > 94 {
		return 0, errors.New("The largest Fibonacci number that will fit in a uint64 is F(94)")
	}

	fib, hit := fibonacciMap[n]
	if hit {
		return fib, nil
	} else {
		// get the last two fibonacci numbers, recursively if needed
		nMinusOne, err := getFibonacci(n - 1)
		if err != nil {
			return 0, err
		}
		nMinusTwo, err := getFibonacci(n - 2)
		if err != nil {
			return 0, err
		}
		newFib := nMinusOne + nMinusTwo

		// store it so we don't need to calculate it in future
		fibonacciMap[n] = newFib
		return newFib, nil
	}
}
