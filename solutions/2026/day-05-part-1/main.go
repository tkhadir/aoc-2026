package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
	"strings"
)

type button struct {
	kind    string
	arg1    string
	arg2    string
	factor  *big.Int
	divisor *big.Int
}

func parseButtons(input string) ([]button, error) {
	var buttons []button

	for pos := 0; pos < len(input); {
		start := strings.IndexByte(input[pos:], '[')
		if start < 0 {
			if strings.TrimSpace(input[pos:]) != "" {
				return nil, fmt.Errorf("unexpected text outside button brackets")
			}
			break
		}
		pos += start
		endRel := strings.IndexByte(input[pos+1:], ']')
		if endRel < 0 {
			return nil, fmt.Errorf("unterminated button at byte %d", pos)
		}
		end := pos + 1 + endRel
		token := strings.TrimSpace(input[pos+1 : end])
		pos = end + 1

		if token == "" {
			return nil, fmt.Errorf("empty button")
		}
		switch token {
		case "oct", "bksp":
			buttons = append(buttons, button{kind: token})
		default:
			if strings.HasPrefix(token, "*") {
				arg := strings.TrimSpace(strings.TrimPrefix(token, "*"))
				n, ok := new(big.Int).SetString(arg, 10)
				if !ok || n.Sign() < 0 {
					return nil, fmt.Errorf("invalid multiply button [%s]", token)
				}
				buttons = append(buttons, button{kind: "mul", arg1: arg, factor: n})
			} else if strings.HasPrefix(token, "/") {
				arg := strings.TrimSpace(strings.TrimPrefix(token, "/"))
				n, ok := new(big.Int).SetString(arg, 10)
				if !ok || n.Sign() <= 0 {
					return nil, fmt.Errorf("invalid divide button [%s]", token)
				}
				buttons = append(buttons, button{kind: "div", arg1: arg, divisor: n})
			} else if strings.Contains(token, "->") {
				parts := strings.Split(token, "->")
				if len(parts) != 2 {
					return nil, fmt.Errorf("invalid replace button [%s]", token)
				}
				from := strings.TrimSpace(parts[0])
				to := strings.TrimSpace(parts[1])
				if _, ok := new(big.Int).SetString(from, 10); !ok {
					return nil, fmt.Errorf("invalid replace button [%s]", token)
				}
				if _, ok := new(big.Int).SetString(to, 10); !ok {
					return nil, fmt.Errorf("invalid replace button [%s]", token)
				}
				buttons = append(buttons, button{kind: "replace", arg1: from, arg2: to})
			} else {
				n, ok := new(big.Int).SetString(token, 10)
				if !ok || n.Sign() < 0 {
					return nil, fmt.Errorf("invalid append button [%s]", token)
				}
				buttons = append(buttons, button{kind: "append", arg1: token})
			}
		}
	}

	if len(buttons) == 0 {
		return nil, fmt.Errorf("no buttons found")
	}
	return buttons, nil
}

func applyButton(value *big.Int, b button) (*big.Int, error) {
	result := new(big.Int)

	switch b.kind {
	case "append":
		if value.Sign() == 0 {
			n, ok := new(big.Int).SetString(b.arg1, 10)
			if !ok {
				return nil, fmt.Errorf("invalid append value %q", b.arg1)
			}
			result.Set(n)
		} else {
			n, ok := new(big.Int).SetString(value.String()+b.arg1, 10)
			if !ok {
				return nil, fmt.Errorf("cannot append %q to %q", b.arg1, value.String())
			}
			result.Set(n)
		}
	case "mul":
		result.Mul(value, b.factor)
	case "div":
		result.Quo(value, b.divisor)
	case "replace":
		replaced := strings.ReplaceAll(value.String(), b.arg1, b.arg2)
		n, ok := new(big.Int).SetString(replaced, 10)
		if !ok {
			return nil, fmt.Errorf("replace produced invalid value %q", replaced)
		}
		result.Set(n)
	case "oct":
		octal := value.Text(8)
		n, ok := new(big.Int).SetString(octal, 10)
		if !ok {
			return nil, fmt.Errorf("octal conversion produced invalid value %q", octal)
		}
		result.Set(n)
	case "bksp":
		s := value.String()
		if len(s) <= 1 {
			result.SetUint64(0)
		} else {
			n, ok := new(big.Int).SetString(s[:len(s)-1], 10)
			if !ok {
				return nil, fmt.Errorf("backspace produced invalid value %q", s[:len(s)-1])
			}
			result.Set(n)
		}
	default:
		return nil, fmt.Errorf("unknown button type %q", b.kind)
	}

	return result, nil
}

func solve(input string) (string, error) {
	buttons, err := parseButtons(input)
	if err != nil {
		return "", err
	}

	reachable := make(map[string]struct{})
	current := map[string]*big.Int{"0": new(big.Int)}

	for depth := 0; depth <= 3; depth++ {
		for valueKey := range current {
			reachable[valueKey] = struct{}{}
		}
		if depth == 3 {
			break
		}

		next := make(map[string]*big.Int)
		for _, value := range current {
			for _, b := range buttons {
				result, err := applyButton(value, b)
				if err != nil {
					return "", err
				}
				key := result.String()
				if _, exists := reachable[key]; !exists {
					next[key] = new(big.Int).Set(result)
				}
			}
		}
		current = next
	}

	sum := new(big.Int)
	for value := range reachable {
		n, ok := new(big.Int).SetString(value, 10)
		if !ok {
			return "", fmt.Errorf("invalid reachable value %q", value)
		}
		sum.Add(sum, n)
	}
	return sum.String(), nil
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
