package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type buttonKind int

const (
	appendButton buttonKind = iota
	multiplyButton
	divideButton
	replaceButton
	octalButton
	backspaceButton
)

type button struct {
	kind  buttonKind
	value int64
	from  string
	to    string
}

func parseButtons(input string) ([]button, error) {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return nil, fmt.Errorf("no buttons provided")
	}

	buttons := make([]button, 0, len(fields))
	for _, field := range fields {
		if len(field) < 3 || field[0] != '[' || field[len(field)-1] != ']' {
			return nil, fmt.Errorf("invalid button %q", field)
		}
		spec := field[1 : len(field)-1]

		switch spec {
		case "oct":
			buttons = append(buttons, button{kind: octalButton})
			continue
		case "bksp":
			buttons = append(buttons, button{kind: backspaceButton})
			continue
		}

		if strings.Contains(spec, "->") {
			parts := strings.Split(spec, "->")
			if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
				return nil, fmt.Errorf("invalid replacement button %q", field)
			}
			if _, err := parseNonNegative(parts[0]); err != nil {
				return nil, fmt.Errorf("invalid replacement source in %q: %w", field, err)
			}
			if _, err := parseNonNegative(parts[1]); err != nil {
				return nil, fmt.Errorf("invalid replacement result in %q: %w", field, err)
			}
			buttons = append(buttons, button{kind: replaceButton, from: parts[0], to: parts[1]})
			continue
		}

		if strings.HasPrefix(spec, "*") || strings.HasPrefix(spec, "/") {
			numberText := spec[1:]
			value, err := parseNonNegative(numberText)
			if err != nil {
				return nil, fmt.Errorf("invalid numeric button %q: %w", field, err)
			}
			if spec[0] == '*' {
				buttons = append(buttons, button{kind: multiplyButton, value: value})
			} else {
				if value == 0 {
					return nil, fmt.Errorf("division by zero in button %q", field)
				}
				buttons = append(buttons, button{kind: divideButton, value: value})
			}
			continue
		}

		value, err := parseNonNegative(spec)
		if err != nil {
			return nil, fmt.Errorf("invalid append button %q: %w", field, err)
		}
		buttons = append(buttons, button{kind: appendButton, value: value})
	}

	return buttons, nil
}

func parseNonNegative(text string) (int64, error) {
	if text == "" {
		return 0, fmt.Errorf("empty number")
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("%q is not a non-negative integer", text)
		}
	}
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0, err
	}
	return value, nil
}

func applyButton(value int64, b button) int64 {
	switch b.kind {
	case appendButton:
		var next int64
		if value == 0 {
			next = b.value
		} else {
			if value > 9999/10 {
				return value
			}
			appended := strconv.FormatInt(b.value, 10)
			text := strconv.FormatInt(value, 10) + appended
			parsed, err := strconv.ParseInt(text, 10, 64)
			if err != nil || parsed > 9999 {
				return value
			}
			next = parsed
		}
		if next > 9999 {
			return value
		}
		return next

	case multiplyButton:
		if b.value != 0 && value > 9999/b.value {
			return value
		}
		next := value * b.value
		if next > 9999 {
			return value
		}
		return next

	case divideButton:
		return value / b.value

	case replaceButton:
		text := strings.ReplaceAll(strconv.FormatInt(value, 10), b.from, b.to)
		if len(text) > 4 {
			return value
		}
		next, err := strconv.ParseInt(text, 10, 64)
		if err != nil || next < 0 || next > 9999 {
			return value
		}
		return next

	case octalButton:
		text := strconv.FormatInt(value, 8)
		next, err := strconv.ParseInt(text, 10, 64)
		if err != nil || next > 9999 {
			return value
		}
		return next

	case backspaceButton:
		if value < 10 {
			return 0
		}
		return value / 10
	}

	return value
}

func solve(input string) (string, error) {
	buttons, err := parseButtons(input)
	if err != nil {
		return "", err
	}

	reachable := []bool{true}
	reachable = append(reachable, make([]bool, 9999)...)
	queue := []int64{0}

	for len(queue) > 0 {
		value := queue[0]
		queue = queue[1:]

		for _, b := range buttons {
			next := applyButton(value, b)
			index := int(next)
			if !reachable[index] {
				reachable[index] = true
				queue = append(queue, next)
			}
		}
	}

	var sum int64
	for value, found := range reachable {
		if found {
			sum += int64(value)
		}
	}
	return strconv.FormatInt(sum, 10), nil
}

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read input:", err)
		os.Exit(1)
	}

	answer, err := solve(string(input))
	if err != nil {
		fmt.Fprintln(os.Stderr, "solve:", err)
		os.Exit(1)
	}
	fmt.Println(answer)
}
