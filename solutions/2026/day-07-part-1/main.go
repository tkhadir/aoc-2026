package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
	"regexp"
)

type instruction struct {
	kind         string
	name, other1 string
	other2       string
	x, y         *big.Int
}

var (
	atPattern      = regexp.MustCompile(`^([A-Z]+)[[:space:]]+is[[:space:]]+at[[:space:]]+([+-]?[0-9]+)[[:space:]]*,[[:space:]]*([+-]?[0-9]+)$`)
	offsetPattern  = regexp.MustCompile(`^([A-Z]+)[[:space:]]+is[[:space:]]+([+-]?[0-9]+)[[:space:]]*,[[:space:]]*([+-]?[0-9]+)[[:space:]]+from[[:space:]]+([A-Z]+)$`)
	betweenPattern = regexp.MustCompile(`^([A-Z]+)[[:space:]]+is[[:space:]]+between[[:space:]]+([A-Z]+)[[:space:]]+and[[:space:]]+([A-Z]+)$`)
)

func solve(input string) (string, error) {
	instructions, names, err := parseInstructions(input)
	if err != nil {
		return "", err
	}
	if _, ok := names["SHOVEL"]; !ok {
		return "", fmt.Errorf("SHOVEL location is missing")
	}

	index := make(map[string]int, len(names))
	i := 0
	for name := range names {
		index[name] = i
		i++
	}

	targetIndex := index["SHOVEL"]
	x, err := solveCoordinate(instructions, index, true, targetIndex)
	if err != nil {
		return "", fmt.Errorf("solve x coordinates: %w", err)
	}
	y, err := solveCoordinate(instructions, index, false, targetIndex)
	if err != nil {
		return "", fmt.Errorf("solve y coordinates: %w", err)
	}

	xc, err := integerCoordinate(x[targetIndex])
	if err != nil {
		return "", fmt.Errorf("SHOVEL x coordinate: %w", err)
	}
	yc, err := integerCoordinate(y[targetIndex])
	if err != nil {
		return "", fmt.Errorf("SHOVEL y coordinate: %w", err)
	}
	return fmt.Sprintf("%s,%s", xc.String(), yc.String()), nil
}

func parseInstructions(input string) ([]instruction, map[string]bool, error) {
	var instructions []instruction
	names := make(map[string]bool)

	for lineNumber, line := range splitLines(input) {
		if line == "" {
			continue
		}
		if matches := atPattern.FindStringSubmatch(line); matches != nil {
			x, ok := new(big.Int).SetString(matches[2], 10)
			if !ok {
				return nil, nil, fmt.Errorf("line %d: invalid x coordinate %q", lineNumber+1, matches[2])
			}
			y, ok := new(big.Int).SetString(matches[3], 10)
			if !ok {
				return nil, nil, fmt.Errorf("line %d: invalid y coordinate %q", lineNumber+1, matches[3])
			}
			instructions = append(instructions, instruction{kind: "at", name: matches[1], x: x, y: y})
			names[matches[1]] = true
			continue
		}
		if matches := offsetPattern.FindStringSubmatch(line); matches != nil {
			x, ok := new(big.Int).SetString(matches[2], 10)
			if !ok {
				return nil, nil, fmt.Errorf("line %d: invalid x offset %q", lineNumber+1, matches[2])
			}
			y, ok := new(big.Int).SetString(matches[3], 10)
			if !ok {
				return nil, nil, fmt.Errorf("line %d: invalid y offset %q", lineNumber+1, matches[3])
			}
			instructions = append(instructions, instruction{kind: "offset", name: matches[1], other1: matches[4], x: x, y: y})
			names[matches[1]] = true
			names[matches[4]] = true
			continue
		}
		if matches := betweenPattern.FindStringSubmatch(line); matches != nil {
			instructions = append(instructions, instruction{kind: "between", name: matches[1], other1: matches[2], other2: matches[3]})
			names[matches[1]] = true
			names[matches[2]] = true
			names[matches[3]] = true
			continue
		}
		return nil, nil, fmt.Errorf("line %d: unrecognized instruction %q", lineNumber+1, line)
	}
	return instructions, names, nil
}

func splitLines(input string) []string {
	lines := make([]string, 0)
	start := 0
	for i, r := range input {
		if r == '\n' {
			line := trimSpace(input[start:i])
			lines = append(lines, line)
			start = i + 1
		}
	}
	if start < len(input) {
		lines = append(lines, trimSpace(input[start:]))
	}
	return lines
}

func trimSpace(s string) string {
	for len(s) > 0 {
		switch s[0] {
		case ' ', '\t', '\r':
			s = s[1:]
		default:
			goto right
		}
	}
right:
	for len(s) > 0 {
		switch s[len(s)-1] {
		case ' ', '\t', '\r':
			s = s[:len(s)-1]
		default:
			return s
		}
	}
	return s
}

func solveCoordinate(instructions []instruction, index map[string]int, xCoordinate bool, requiredIndex int) ([]*big.Rat, error) {
	n := len(index)
	rows := make([][]*big.Rat, 0)
	for _, inst := range instructions {
		row := make([]*big.Rat, n+1)
		for j := 0; j <= n; j++ {
			row[j] = new(big.Rat)
		}

		switch inst.kind {
		case "at":
			row[index[inst.name]].SetInt64(1)
			value := inst.y
			if xCoordinate {
				value = inst.x
			}
			row[n].SetInt(value)
		case "offset":
			row[index[inst.name]].SetInt64(1)
			row[index[inst.other1]].SetInt64(-1)
			value := inst.y
			if xCoordinate {
				value = inst.x
			}
			row[n].SetInt(value)
		case "between":
			row[index[inst.name]].SetInt64(2)
			row[index[inst.other1]].SetInt64(-1)
			row[index[inst.other2]].SetInt64(-1)
		}
		rows = append(rows, row)
	}
	return gaussianSolve(rows, n, requiredIndex)
}

func gaussianSolve(rows [][]*big.Rat, n, requiredIndex int) ([]*big.Rat, error) {
	pivotColumns := make([]int, 0)
	pivotRow := 0

	for column := 0; column < n && pivotRow < len(rows); column++ {
		selected := -1
		for r := pivotRow; r < len(rows); r++ {
			if rows[r][column].Sign() != 0 {
				selected = r
				break
			}
		}
		if selected == -1 {
			continue
		}
		rows[pivotRow], rows[selected] = rows[selected], rows[pivotRow]

		pivot := new(big.Rat).Set(rows[pivotRow][column])
		for c := 0; c <= n; c++ {
			rows[pivotRow][c].Quo(rows[pivotRow][c], pivot)
		}
		for r := 0; r < len(rows); r++ {
			if r == pivotRow || rows[r][column].Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Set(rows[r][column])
			for c := 0; c <= n; c++ {
				product := new(big.Rat).Mul(factor, rows[pivotRow][c])
				rows[r][c].Sub(rows[r][c], product)
			}
		}
		pivotColumns = append(pivotColumns, column)
		pivotRow++
	}

	for _, row := range rows {
		allZero := true
		for c := 0; c < n; c++ {
			if row[c].Sign() != 0 {
				allZero = false
				break
			}
		}
		if allZero && row[n].Sign() != 0 {
			return nil, fmt.Errorf("location equations are inconsistent")
		}
	}

	solution := make([]*big.Rat, n)
	pivotSet := make(map[int]bool)
	for _, column := range pivotColumns {
		pivotSet[column] = true
	}
	for column := 0; column < n; column++ {
		solution[column] = new(big.Rat)
	}
	if !pivotSet[requiredIndex] {
		return nil, fmt.Errorf("SHOVEL location cannot be determined uniquely")
	}
	for r, column := range pivotColumns {
		if column == requiredIndex {
			for c := 0; c < n; c++ {
				if c != requiredIndex && !pivotSet[c] && rows[r][c].Sign() != 0 {
					return nil, fmt.Errorf("SHOVEL location cannot be determined uniquely")
				}
			}
		}
		solution[column] = new(big.Rat).Set(rows[r][n])
	}
	return solution, nil
}

func integerCoordinate(value *big.Rat) (*big.Int, error) {
	if value == nil {
		return nil, fmt.Errorf("coordinate is missing")
	}
	if value.Denom().Cmp(big.NewInt(1)) != 0 {
		return nil, fmt.Errorf("coordinate %s is not an integer", value.RatString())
	}
	return new(big.Int).Set(value.Num()), nil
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
