package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func instructionIndex(instruction byte) (int, bool) {
	switch instruction {
	case 'r':
		return 0, true
	case 'o':
		return 1, true
	case 'y':
		return 2, true
	case 'g':
		return 3, true
	case 'b':
		return 4, true
	case 'v':
		return 5, true
	default:
		return 0, false
	}
}

func solve(input string) (string, error) {
	program := strings.TrimSpace(input)
	if program == "" {
		return "", fmt.Errorf("empty puzzle input")
	}

	counts := [6]int{}
	for i := 0; i < len(program); i++ {
		index, ok := instructionIndex(program[i])
		if !ok {
			return "", fmt.Errorf("invalid instruction %q at position %d", program[i], i)
		}
		counts[index]++
	}

	const maxInt64 = int64(1<<63 - 1)
	current := 0
	total := int64(0)

	for i := 0; i < len(program); i++ {
		bestColor := -1
		bestDistance := -1

		for target := 0; target < 6; target++ {
			if counts[target] == 0 {
				continue
			}

			distance := (target - current + 6) % 6
			if distance == 0 {
				distance = 6
			}
			if distance > bestDistance {
				bestColor = target
				bestDistance = distance
			}
		}

		if bestColor < 0 {
			return "", fmt.Errorf("no instructions remain at position %d", i)
		}
		if total > maxInt64-int64(bestDistance) {
			return "", fmt.Errorf("distance total overflow")
		}
		total += int64(bestDistance)
		counts[bestColor]--
		current = bestColor
	}

	return fmt.Sprintf("%d", total), nil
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
