package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"strings"
)

var waypointIndex = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func solve(input string) (string, error) {
	program := strings.TrimSpace(input)
	current := waypointIndex['r']
	var distance int64

	for i := 0; i < len(program); i++ {
		target, ok := waypointIndex[program[i]]
		if !ok {
			return "", fmt.Errorf("invalid instruction %q at position %d", program[i], i)
		}

		step := (target - current + 6) % 6
		if step == 0 {
			step = 6
		}
		if distance > math.MaxInt64-int64(step) {
			return "", fmt.Errorf("distance overflow after instruction %d", i)
		}
		distance += int64(step)
		current = target
	}

	return fmt.Sprintf("%d", distance), nil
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
