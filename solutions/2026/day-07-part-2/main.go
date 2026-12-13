package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
	"regexp"
	"strings"
)

type relationKind int

const (
	atRelation relationKind = iota
	fromRelation
	betweenRelation
)

type relation struct {
	kind relationKind
	name string
	refs [2]string
	x    *big.Rat
	y    *big.Rat
	dx   *big.Rat
	dy   *big.Rat
}

var (
	atPattern      = regexp.MustCompile(`^([A-Z]+)\s+is at\s+([+-]?\d+)\s*,\s*([+-]?\d+)$`)
	fromPattern    = regexp.MustCompile(`^([A-Z]+)\s+is\s+([+-]?\d+)\s*,\s*([+-]?\d+)\s+from\s+([A-Z]+)$`)
	betweenPattern = regexp.MustCompile(`^([A-Z]+)\s+is between\s+([A-Z]+)\s+and\s+([A-Z]+)$`)
)

func ratFromString(s string) (*big.Rat, error) {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, fmt.Errorf("invalid integer %q", s)
	}
	return r, nil
}

func parseRelations(input string) ([]relation, map[string]struct{}, error) {
	names := make(map[string]struct{})
	var relations []relation

	for lineNumber, rawLine := range strings.Split(input, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if match := atPattern.FindStringSubmatch(line); match != nil {
			x, err := ratFromString(match[2])
			if err != nil {
				return nil, nil, fmt.Errorf("line %d: %w", lineNumber+1, err)
			}
			y, err := ratFromString(match[3])
			if err != nil {
				return nil, nil, fmt.Errorf("line %d: %w", lineNumber+1, err)
			}
			names[match[1]] = struct{}{}
			relations = append(relations, relation{
				kind: atRelation,
				name: match[1],
				x:    x,
				y:    y,
			})
			continue
		}

		if match := fromPattern.FindStringSubmatch(line); match != nil {
			dx, err := ratFromString(match[2])
			if err != nil {
				return nil, nil, fmt.Errorf("line %d: %w", lineNumber+1, err)
			}
			dy, err := ratFromString(match[3])
			if err != nil {
				return nil, nil, fmt.Errorf("line %d: %w", lineNumber+1, err)
			}
			names[match[1]] = struct{}{}
			names[match[4]] = struct{}{}
			relations = append(relations, relation{
				kind: fromRelation,
				name: match[1],
				refs: [2]string{match[4], ""},
				dx:   dx,
				dy:   dy,
			})
			continue
		}

		if match := betweenPattern.FindStringSubmatch(line); match != nil {
			names[match[1]] = struct{}{}
			names[match[2]] = struct{}{}
			names[match[3]] = struct{}{}
			relations = append(relations, relation{
				kind: betweenRelation,
				name: match[1],
				refs: [2]string{match[2], match[3]},
			})
			continue
		}

		return nil, nil, fmt.Errorf("line %d: unrecognized instruction %q", lineNumber+1, line)
	}

	return relations, names, nil
}

func addCoefficient(row []*big.Rat, index int, coefficient int64) {
	row[index].Add(row[index], new(big.Rat).SetInt64(coefficient))
}

func makeMatrix(rowCount, columnCount int) [][]*big.Rat {
	matrix := make([][]*big.Rat, rowCount)
	for i := range matrix {
		matrix[i] = make([]*big.Rat, columnCount+1)
		for j := range matrix[i] {
			matrix[i][j] = new(big.Rat)
		}
	}
	return matrix
}

func solveLinearSystem(matrix [][]*big.Rat, variableCount int) ([]*big.Rat, map[int]bool, error) {
	rowCount := len(matrix)
	pivotColumns := make([]int, 0, variableCount)
	pivotRow := 0

	for column := 0; column < variableCount && pivotRow < rowCount; column++ {
		selected := -1
		for row := pivotRow; row < rowCount; row++ {
			if matrix[row][column].Sign() != 0 {
				selected = row
				break
			}
		}
		if selected < 0 {
			continue
		}

		matrix[pivotRow], matrix[selected] = matrix[selected], matrix[pivotRow]
		pivot := new(big.Rat).Set(matrix[pivotRow][column])
		for j := column; j <= variableCount; j++ {
			matrix[pivotRow][j].Quo(matrix[pivotRow][j], pivot)
		}

		for row := 0; row < rowCount; row++ {
			if row == pivotRow || matrix[row][column].Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Set(matrix[row][column])
			for j := column; j <= variableCount; j++ {
				term := new(big.Rat).Mul(factor, matrix[pivotRow][j])
				matrix[row][j].Sub(matrix[row][j], term)
			}
		}

		pivotColumns = append(pivotColumns, column)
		pivotRow++
	}

	for row := 0; row < rowCount; row++ {
		allZero := true
		for column := 0; column < variableCount; column++ {
			if matrix[row][column].Sign() != 0 {
				allZero = false
				break
			}
		}
		if allZero && matrix[row][variableCount].Sign() != 0 {
			return nil, nil, fmt.Errorf("location instructions are inconsistent")
		}
	}

	solution := make([]*big.Rat, variableCount)
	for i := range solution {
		solution[i] = new(big.Rat)
	}
	pivotSet := make(map[int]bool)
	isPivotColumn := make([]bool, variableCount)
	for _, column := range pivotColumns {
		isPivotColumn[column] = true
	}
	for row, column := range pivotColumns {
		solution[column].Set(matrix[row][variableCount])
		unique := true
		for freeColumn := 0; freeColumn < variableCount; freeColumn++ {
			if !isPivotColumn[freeColumn] && matrix[row][freeColumn].Sign() != 0 {
				unique = false
				break
			}
		}
		if unique {
			pivotSet[column] = true
		}
	}
	return solution, pivotSet, nil
}

func solveForTarget(input, targetName string) (string, error) {
	relations, names, err := parseRelations(input)
	if err != nil {
		return "", err
	}
	if len(relations) == 0 {
		return "", fmt.Errorf("input contains no location instructions")
	}
	if _, ok := names[targetName]; !ok {
		return "", fmt.Errorf("location %s is not defined", targetName)
	}

	nameToIndex := make(map[string]int, len(names))
	index := 0
	for name := range names {
		nameToIndex[name] = index
		index++
	}

	equationCount := len(relations)
	xMatrix := makeMatrix(equationCount, index)
	yMatrix := makeMatrix(equationCount, index)
	for row, item := range relations {
		target := nameToIndex[item.name]

		switch item.kind {
		case atRelation:
			addCoefficient(xMatrix[row], target, 1)
			xMatrix[row][index].Set(item.x)
			addCoefficient(yMatrix[row], target, 1)
			yMatrix[row][index].Set(item.y)
		case fromRelation:
			source := nameToIndex[item.refs[0]]
			addCoefficient(xMatrix[row], target, 1)
			addCoefficient(xMatrix[row], source, -1)
			xMatrix[row][index].Set(item.dx)
			addCoefficient(yMatrix[row], target, 1)
			addCoefficient(yMatrix[row], source, -1)
			yMatrix[row][index].Set(item.dy)
		case betweenRelation:
			first := nameToIndex[item.refs[0]]
			second := nameToIndex[item.refs[1]]
			addCoefficient(xMatrix[row], target, 2)
			addCoefficient(xMatrix[row], first, -1)
			addCoefficient(xMatrix[row], second, -1)
			addCoefficient(yMatrix[row], target, 2)
			addCoefficient(yMatrix[row], first, -1)
			addCoefficient(yMatrix[row], second, -1)
		}
	}

	xSolution, xPivots, err := solveLinearSystem(xMatrix, index)
	if err != nil {
		return "", err
	}
	ySolution, yPivots, err := solveLinearSystem(yMatrix, index)
	if err != nil {
		return "", err
	}

	targetIndex := nameToIndex[targetName]
	if !xPivots[targetIndex] || !yPivots[targetIndex] {
		return "", fmt.Errorf("location %s is not uniquely determined", targetName)
	}
	return formatCoordinate(xSolution[targetIndex]) + "," + formatCoordinate(ySolution[targetIndex]), nil
}

func formatCoordinate(value *big.Rat) string {
	if value.IsInt() {
		return value.Num().String()
	}
	return value.RatString()
}

func solve(input string) (string, error) {
	return solveForTarget(input, "X")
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
