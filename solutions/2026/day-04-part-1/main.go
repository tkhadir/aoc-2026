package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func solve(input string) (string, error) {
	lines := strings.Fields(input)
	if len(lines) == 0 {
		return "", fmt.Errorf("expected at least one barcode")
	}

	total := 0
	for lineNumber, barcode := range lines {
		for _, color := range barcode {
			switch color {
			case 'r', 'o', 'y', 'g', 'b', 'v', '?':
			default:
				return "", fmt.Errorf("invalid color %q in barcode %d", color, lineNumber+1)
			}
		}

		minimum := shortestInstructions(barcode)
		if minimum > 0 {
			total += minimum
		}
	}

	return fmt.Sprintf("%d", total), nil
}

func shortestInstructions(barcode string) int {
	for period := 1; period <= len(barcode); period++ {
		colors := make([]byte, period)
		valid := true
		for i := 0; i < len(barcode); i++ {
			color := barcode[i]
			if color == '?' {
				continue
			}
			position := i % period
			if colors[position] != 0 && colors[position] != color {
				valid = false
				break
			}
			colors[position] = color
		}
		if valid {
			return period
		}
	}
	return 0
}

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read input: %v\n", err)
		os.Exit(1)
	}

	answer, err := solve(string(input))
	if err != nil {
		fmt.Fprintf(os.Stderr, "solve: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(answer)
}
