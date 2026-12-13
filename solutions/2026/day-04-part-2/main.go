package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

func shortestInstructions(barcode string) (int, error) {
	if barcode == "" {
		return 0, fmt.Errorf("barcode is empty")
	}

	for i := range barcode {
		switch barcode[i] {
		case 'r', 'o', 'y', 'g', 'b', 'v', '?':
		default:
			return 0, fmt.Errorf("invalid barcode character %q at position %d", barcode[i], i)
		}
	}

	for period := 1; period <= len(barcode); period++ {
		pattern := make([]byte, period)
		valid := true
		for i := 0; i < len(barcode); i++ {
			color := barcode[i]
			if color == '?' {
				continue
			}

			position := i % period
			if pattern[position] == '?' {
				pattern[position] = color
			} else if pattern[position] == 0 {
				pattern[position] = color
			} else if pattern[position] != color {
				valid = false
				break
			}
		}
		if valid {
			return period, nil
		}
	}

	return len(barcode), nil
}

func solve(input string) (string, error) {
	barcode := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, input)

	answer, err := shortestInstructions(barcode)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d", answer), nil
}

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	answer, err := solve(string(input))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(answer)
}
