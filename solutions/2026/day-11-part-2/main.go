package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
	"sort"
	"strings"
)

type instruction struct {
	op        byte
	value     *big.Int
	threshold *big.Int
	greater   bool
}

type interval struct {
	lo *big.Int
	hi *big.Int
}

func cloneBig(n *big.Int) *big.Int {
	if n == nil {
		return nil
	}
	return new(big.Int).Set(n)
}

func cloneInterval(v interval) interval {
	return interval{lo: cloneBig(v.lo), hi: cloneBig(v.hi)}
}

func parseInteger(s string) (*big.Int, error) {
	s = strings.TrimSpace(s)
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return nil, fmt.Errorf("invalid integer %q", s)
	}
	return n, nil
}

func parseInstructions(input string) ([]instruction, error) {
	lines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	result := make([]instruction, 0, len(lines))

	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 5 && len(fields) != 9 {
			return nil, fmt.Errorf("line %d: malformed instruction %q", i+1, line)
		}
		if fields[0] != "acc" || fields[1] != "=" {
			return nil, fmt.Errorf("line %d: expected accumulator assignment", i+1)
		}

		inst := instruction{}
		if fields[2] == "acc" {
			if fields[3] != "+" {
				return nil, fmt.Errorf("line %d: invalid accumulator operation", i+1)
			}
			inst.op = '+'
		} else {
			if fields[3] != "-" || fields[4] != "acc" {
				return nil, fmt.Errorf("line %d: invalid subtraction operation", i+1)
			}
			inst.op = '-'
		}

		var err error
		if inst.op == '+' {
			inst.value, err = parseInteger(fields[4])
		} else {
			inst.value, err = parseInteger(fields[2])
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}

		if len(fields) == 9 {
			if fields[5] != "if" || fields[6] != "acc" {
				return nil, fmt.Errorf("line %d: malformed condition", i+1)
			}
			inst.threshold, err = parseInteger(fields[8])
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", i+1, err)
			}
			switch fields[7] {
			case "<":
				inst.greater = false
			case ">":
				inst.greater = true
			default:
				return nil, fmt.Errorf("line %d: invalid condition operator %q", i+1, fields[7])
			}
		}
		result = append(result, inst)
	}
	return result, nil
}

func intersect(a, b interval) (interval, bool) {
	lo := cloneBig(a.lo)
	if b.lo != nil && (lo == nil || b.lo.Cmp(lo) > 0) {
		lo = cloneBig(b.lo)
	}
	hi := cloneBig(a.hi)
	if b.hi != nil && (hi == nil || b.hi.Cmp(hi) < 0) {
		hi = cloneBig(b.hi)
	}
	if lo != nil && hi != nil && lo.Cmp(hi) > 0 {
		return interval{}, false
	}
	return interval{lo: lo, hi: hi}, true
}

func shift(v interval, amount *big.Int) interval {
	result := cloneInterval(v)
	if result.lo != nil {
		result.lo.Add(result.lo, amount)
	}
	if result.hi != nil {
		result.hi.Add(result.hi, amount)
	}
	return result
}

func negateAround(v interval, constant *big.Int) interval {
	result := interval{}
	if v.hi != nil {
		result.lo = new(big.Int).Sub(cloneBig(constant), cloneBig(v.hi))
	}
	if v.lo != nil {
		result.hi = new(big.Int).Sub(cloneBig(constant), cloneBig(v.lo))
	}
	return result
}

func lessThanThreshold(t *big.Int) interval {
	return interval{lo: nil, hi: new(big.Int).Sub(cloneBig(t), big.NewInt(1))}
}

func greaterThanThreshold(t *big.Int) interval {
	return interval{lo: new(big.Int).Add(cloneBig(t), big.NewInt(1)), hi: nil}
}

func atLeastThreshold(t *big.Int) interval {
	return interval{lo: cloneBig(t), hi: nil}
}

func atMostThreshold(t *big.Int) interval {
	return interval{lo: nil, hi: cloneBig(t)}
}

func reverseInstruction(inst instruction, values []interval) []interval {
	result := make([]interval, 0, len(values)*2)
	for _, v := range values {
		if inst.threshold == nil {
			if inst.op == '+' {
				result = append(result, shift(v, new(big.Int).Neg(cloneBig(inst.value))))
			} else {
				result = append(result, negateAround(v, inst.value))
			}
			continue
		}

		var operated, identity interval
		if inst.greater {
			operated = greaterThanThreshold(inst.threshold)
			identity = atMostThreshold(inst.threshold)
		} else {
			operated = lessThanThreshold(inst.threshold)
			identity = atLeastThreshold(inst.threshold)
		}

		if inst.op == '+' {
			shifted := shift(v, new(big.Int).Neg(cloneBig(inst.value)))
			if part, ok := intersect(shifted, operated); ok {
				result = append(result, part)
			}
			if part, ok := intersect(v, identity); ok {
				result = append(result, part)
			}
		} else {
			flipped := negateAround(v, inst.value)
			if part, ok := intersect(flipped, operated); ok {
				result = append(result, part)
			}
			if part, ok := intersect(v, identity); ok {
				result = append(result, part)
			}
		}
	}
	return normalize(result)
}

func intervalLess(a, b interval) bool {
	if a.lo == nil {
		return b.lo != nil
	}
	if b.lo == nil {
		return false
	}
	if cmp := a.lo.Cmp(b.lo); cmp != 0 {
		return cmp < 0
	}
	if a.hi == nil {
		return false
	}
	if b.hi == nil {
		return true
	}
	return a.hi.Cmp(b.hi) < 0
}

func intervalsTouchOrOverlap(a, b interval) bool {
	if a.hi == nil || b.lo == nil {
		return true
	}
	onePastHi := new(big.Int).Add(cloneBig(a.hi), big.NewInt(1))
	return onePastHi.Cmp(b.lo) >= 0
}

func normalize(values []interval) []interval {
	filtered := values[:0]
	for _, v := range values {
		if v.lo != nil && v.hi != nil && v.lo.Cmp(v.hi) > 0 {
			continue
		}
		filtered = append(filtered, cloneInterval(v))
	}
	sort.Slice(filtered, func(i, j int) bool {
		return intervalLess(filtered[i], filtered[j])
	})

	result := make([]interval, 0, len(filtered))
	for _, v := range filtered {
		if len(result) == 0 {
			result = append(result, cloneInterval(v))
			continue
		}
		last := &result[len(result)-1]
		if intervalsTouchOrOverlap(*last, v) {
			if last.hi == nil || v.hi == nil {
				last.hi = nil
			} else if v.hi.Cmp(last.hi) > 0 {
				last.hi = cloneBig(v.hi)
			}
			if last.lo == nil {
				continue
			}
			if v.lo != nil && (last.lo == nil || v.lo.Cmp(last.lo) < 0) {
				last.lo = cloneBig(v.lo)
			}
		} else {
			result = append(result, cloneInterval(v))
		}
	}
	return result
}

func solve(input string) (string, error) {
	instructions, err := parseInstructions(input)
	if err != nil {
		return "", err
	}

	values := []interval{{lo: big.NewInt(2026), hi: big.NewInt(2026)}}
	for i := len(instructions) - 1; i >= 0; i-- {
		values = reverseInstruction(instructions[i], values)
		if len(values) == 0 {
			return "0", nil
		}
	}

	values = normalize(values)
	total := new(big.Int)
	for _, v := range values {
		if v.lo == nil || v.hi == nil {
			return "", fmt.Errorf("location IDs are not finite")
		}
		width := new(big.Int).Sub(cloneBig(v.hi), cloneBig(v.lo))
		width.Add(width, big.NewInt(1))
		total.Add(total, width)
	}
	return total.String(), nil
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
