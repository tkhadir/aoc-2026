package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const passwordStartIncrease int64 = 100000000000000

type puzzleInput struct {
	seed           string
	passwordStart  int64
	passwordLength int64
}

func parseInput(input string) (puzzleInput, error) {
	var result puzzleInput
	seen := make(map[string]bool)

	for lineNumber, rawLine := range strings.Split(input, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if line == "" {
			continue
		}

		colon := strings.IndexByte(line, ':')
		if colon < 0 {
			return puzzleInput{}, fmt.Errorf("line %d: expected key: value", lineNumber+1)
		}
		key := strings.TrimSpace(line[:colon])
		value := strings.TrimSpace(line[colon+1:])
		if seen[key] {
			return puzzleInput{}, fmt.Errorf("duplicate %q field", key)
		}
		seen[key] = true

		switch key {
		case "Seed":
			if value == "" {
				return puzzleInput{}, fmt.Errorf("Seed must not be empty")
			}
			result.seed = value
		case "Password start":
			start, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return puzzleInput{}, fmt.Errorf("invalid Password start %q: %w", value, err)
			}
			result.passwordStart = start
		case "Password length":
			length, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return puzzleInput{}, fmt.Errorf("invalid Password length %q: %w", value, err)
			}
			result.passwordLength = length
		default:
			return puzzleInput{}, fmt.Errorf("unknown field %q", key)
		}
	}

	if result.seed == "" {
		return puzzleInput{}, fmt.Errorf("missing Seed")
	}
	if !seen["Password start"] {
		return puzzleInput{}, fmt.Errorf("missing Password start")
	}
	if !seen["Password length"] {
		return puzzleInput{}, fmt.Errorf("missing Password length")
	}
	if result.passwordStart < 1 {
		return puzzleInput{}, fmt.Errorf("Password start must be positive")
	}
	if result.passwordLength < 1 {
		return puzzleInput{}, fmt.Errorf("Password length must be positive")
	}
	if result.passwordStart > int64(^uint64(0)>>1)-passwordStartIncrease {
		return puzzleInput{}, fmt.Errorf("Password start is too large")
	}

	return result, nil
}

func solve(input string) (string, error) {
	puzzle, err := parseInput(input)
	if err != nil {
		return "", err
	}

	actualStart := puzzle.passwordStart + passwordStartIncrease
	if actualStart < 1 {
		return "", fmt.Errorf("adjusted Password start is not positive")
	}

	// Password positions in the statement are 1-based.
	firstIndex := actualStart - 1
	if puzzle.passwordLength > int64(^uint64(0)>>1)-firstIndex {
		return "", fmt.Errorf("password range is too large")
	}

	memo := make(map[int64]byte)
	var password strings.Builder
	password.Grow(int(puzzle.passwordLength))

	for offset := int64(0); offset < puzzle.passwordLength; offset++ {
		index := firstIndex + offset
		character, err := characterAt(index, puzzle.seed, memo)
		if err != nil {
			return "", fmt.Errorf("cannot read password character %d: %w", offset+1, err)
		}
		password.WriteByte(character)
	}

	return password.String(), nil
}

func characterAt(index int64, seed string, memo map[int64]byte) (byte, error) {
	if index < 0 {
		return 0, fmt.Errorf("negative string index")
	}
	if index < int64(len(seed)) {
		return seed[index], nil
	}
	if character, ok := memo[index]; ok {
		return character, nil
	}

	// Find the first step N for which S_N is longer than index.
	low, high := int64(1), int64(3000000000)
	for low < high {
		mid := low + (high-low)/2
		length, ok := extendedLength(int64(len(seed)), mid)
		if !ok {
			return 0, fmt.Errorf("string index is too large")
		}
		if length > index {
			high = mid
		} else {
			low = mid + 1
		}
	}

	step := low
	previousLength, ok := extendedLength(int64(len(seed)), step-1)
	if !ok {
		return 0, fmt.Errorf("string index is too large")
	}
	offset := index - previousLength

	// Step N copies the N letters starting at position N, in reverse.
	// A copy at offset j maps to source offset (2*N - 2 - j).
	sourceOffset := 2*step - 2 - offset
	if sourceOffset < 0 {
		return 0, fmt.Errorf("invalid construction state")
	}
	character, err := characterAt(sourceOffset, seed, memo)
	if err != nil {
		return 0, err
	}
	memo[index] = character
	return character, nil
}

func extendedLength(seedLength, step int64) (int64, bool) {
	if step < 0 {
		return 0, false
	}
	if step == 0 {
		return seedLength, true
	}
	if step > (int64(^uint64(0)>>1))/step {
		return 0, false
	}
	triangular := step * (step + 1) / 2
	maxInt := int64(^uint64(0) >> 1)
	if triangular > maxInt-seedLength {
		return 0, false
	}
	return seedLength + triangular, true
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
