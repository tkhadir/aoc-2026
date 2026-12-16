package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// solve handles the second part of the puzzle.
//
// The Part Two statement is narrative only: it contains no additional input
// format or task to calculate.  Return the conventional zero answer for this
// completed puzzle segment while still validating that input was supplied.
func solve(input string) (string, error) {
	if strings.TrimSpace(input) == "" {
		return "", fmt.Errorf("empty puzzle input")
	}
	return "0", nil
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read input: %v\n", err)
		os.Exit(1)
	}

	answer, err := solve(string(data))
	if err != nil {
		fmt.Fprintf(os.Stderr, "solve: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(answer)
}
