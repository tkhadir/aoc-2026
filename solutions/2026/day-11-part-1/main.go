package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

type instruction struct {
	mode      byte
	value     int64
	condition byte
	threshold int64
}

func parseInstructions(input string) ([]instruction, error) {
	lines := strings.Split(input, "\n")
	instructions := make([]instruction, 0, len(lines))

	for index, rawLine := range lines {
		line := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 5 && len(fields) != 9 {
			return nil, fmt.Errorf("line %d: malformed instruction %q", index+1, line)
		}
		if fields[0] != "acc" || fields[1] != "=" || fields[2] == "" {
			return nil, fmt.Errorf("line %d: malformed accumulator assignment", index+1)
		}

		condition := byte(0)
		var threshold int64
		if len(fields) == 9 {
			if fields[5] != "if" || fields[6] != "acc" ||
				(fields[7] != "<" && fields[7] != ">") {
				return nil, fmt.Errorf("line %d: malformed condition", index+1)
			}
			var err error
			threshold, err = parseInt64(fields[8], "condition threshold")
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", index+1, err)
			}
			if fields[7] == "<" {
				condition = '<'
			} else {
				condition = '>'
			}
		}

		var mode byte
		var value int64
		if fields[2] == "acc" {
			if fields[3] != "+" {
				return nil, fmt.Errorf("line %d: expected '+' in acc instruction", index+1)
			}
			var err error
			value, err = parseInt64(fields[4], "accumulator value")
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", index+1, err)
			}
			mode = '+'
		} else {
			if fields[3] != "-" || fields[4] != "acc" {
				return nil, fmt.Errorf("line %d: malformed subtraction instruction", index+1)
			}
			var err error
			value, err = parseInt64(fields[2], "subtraction operand")
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", index+1, err)
			}
			mode = '-'
		}

		instructions = append(instructions, instruction{
			mode: mode, value: value, condition: condition, threshold: threshold,
		})
	}

	if len(instructions) == 0 {
		return nil, fmt.Errorf("input contains no instructions")
	}
	return instructions, nil
}

func parseInt64(text, description string) (int64, error) {
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", description, text, err)
	}
	return value, nil
}

func checkedAdd(acc, value int64) (int64, error) {
	if (value > 0 && acc > math.MaxInt64-value) ||
		(value < 0 && acc < math.MinInt64-value) {
		return 0, fmt.Errorf("accumulator addition overflow: %d + %d", acc, value)
	}
	return acc + value, nil
}

func checkedSubtract(value, acc int64) (int64, error) {
	if (acc < 0 && value > math.MaxInt64+acc) ||
		(acc > 0 && value < math.MinInt64+acc) {
		return 0, fmt.Errorf("accumulator subtraction overflow: %d - %d", value, acc)
	}
	return value - acc, nil
}

func solve(input string) (string, error) {
	instructions, err := parseInstructions(input)
	if err != nil {
		return "", err
	}

	acc := int64(2026)
	for index, ins := range instructions {
		if ins.condition == '<' && acc >= ins.threshold {
			continue
		}
		if ins.condition == '>' && acc <= ins.threshold {
			continue
		}

		if ins.mode == '+' {
			acc, err = checkedAdd(acc, ins.value)
		} else {
			acc, err = checkedSubtract(ins.value, acc)
		}
		if err != nil {
			return "", fmt.Errorf("instruction %d: %w", index+1, err)
		}
	}

	return strconv.FormatInt(acc, 10), nil
}

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to read input:", err)
		os.Exit(1)
	}

	answer, err := solve(string(input))
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to solve:", err)
		os.Exit(1)
	}
	fmt.Println(answer)
}
