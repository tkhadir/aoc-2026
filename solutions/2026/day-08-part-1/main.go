package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func parseInput(input string) (string, int, int, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	values := make(map[string]string)

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		key := ""
		value := ""
		if before, after, ok := strings.Cut(line, ":"); ok {
			key = strings.ToLower(strings.TrimSpace(before))
			value = strings.TrimSpace(after)
		} else {
			lower := strings.ToLower(line)
			switch {
			case strings.HasPrefix(lower, "password start"):
				key = "password start"
				value = strings.TrimSpace(line[len("password start"):])
			case strings.HasPrefix(lower, "password length"):
				key = "password length"
				value = strings.TrimSpace(line[len("password length"):])
			case strings.HasPrefix(lower, "seed"):
				key = "seed"
				value = strings.TrimSpace(line[len("seed"):])
			}
		}

		if key != "" {
			values[key] = value
		}
	}

	seed := values["seed"]
	if seed == "" {
		parts := strings.Fields(strings.TrimSpace(input))
		if len(parts) == 3 {
			seed = parts[0]
			values["password start"] = parts[1]
			values["password length"] = parts[2]
		} else if len(lines) >= 3 {
			seed = strings.TrimSpace(lines[0])
			values["password start"] = strings.TrimSpace(lines[1])
			values["password length"] = strings.TrimSpace(lines[2])
			if _, err := strconv.Atoi(values["password start"]); err != nil {
				seed = ""
			}
		}
	}
	if seed == "" {
		return "", 0, 0, errors.New("missing seed")
	}

	start, err := strconv.Atoi(values["password start"])
	if err != nil {
		return "", 0, 0, fmt.Errorf("invalid password start: %w", err)
	}
	length, err := strconv.Atoi(values["password length"])
	if err != nil {
		return "", 0, 0, fmt.Errorf("invalid password length: %w", err)
	}
	if start < 1 {
		return "", 0, 0, errors.New("password start must be at least 1")
	}
	if length < 1 {
		return "", 0, 0, errors.New("password length must be at least 1")
	}
	if start > int(^uint(0)>>1)-length {
		return "", 0, 0, errors.New("password range is too large")
	}
	return seed, start, length, nil
}

func solve(input string) (string, error) {
	seed, passwordStart, passwordLength, err := parseInput(input)
	if err != nil {
		return "", err
	}

	extended := []byte(seed)
	requiredLength := passwordStart + passwordLength - 1

	for step := 1; len(extended) < requiredLength; step++ {
		sourceStart := step - 1
		sourceEnd := sourceStart + step
		if sourceEnd > len(extended) {
			return "", fmt.Errorf(
				"cannot extend seed at step %d: string length %d is shorter than required source end %d",
				step,
				len(extended),
				sourceEnd,
			)
		}

		for i := sourceEnd - 1; i >= sourceStart; i-- {
			extended = append(extended, extended[i])
		}
	}

	passwordStartIndex := passwordStart - 1
	passwordEndIndex := passwordStartIndex + passwordLength
	return string(extended[passwordStartIndex:passwordEndIndex]), nil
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
