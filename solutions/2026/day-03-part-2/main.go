package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type point struct {
	row int
	col int
}

func parseGrid(input string) ([]string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, fmt.Errorf("input grid is empty")
	}

	lines := strings.Split(input, "\n")
	width := -1
	for r, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			return nil, fmt.Errorf("empty grid row %d", r+1)
		}
		if width == -1 {
			width = len(line)
		} else if len(line) != width {
			return nil, fmt.Errorf("grid row %d has width %d; want %d", r+1, len(line), width)
		}
		for c, ch := range line {
			if ch != '#' && ch != '.' {
				return nil, fmt.Errorf("invalid character %q at row %d, column %d", ch, r+1, c+1)
			}
		}
	}
	return lines, nil
}

func makeSquareKey(a, b, c, d point) [4]point {
	corners := [4]point{a, b, c, d}
	for i := 1; i < len(corners); i++ {
		j := i
		for j > 0 && (corners[j].row < corners[j-1].row ||
			(corners[j].row == corners[j-1].row && corners[j].col < corners[j-1].col)) {
			corners[j], corners[j-1] = corners[j-1], corners[j]
			j--
		}
	}
	return corners
}

func solve(input string) (string, error) {
	grid, err := parseGrid(input)
	if err != nil {
		return "", err
	}

	trees := make([]point, 0)
	treeAt := make(map[point]bool)
	for r, line := range grid {
		for c := 0; c < len(line); c++ {
			if line[c] == '#' {
				p := point{row: r, col: c}
				trees = append(trees, p)
				treeAt[p] = true
			}
		}
	}

	squares := make(map[[4]point]struct{})
	for i := 0; i < len(trees); i++ {
		for j := i + 1; j < len(trees); j++ {
			a := trees[i]
			b := trees[j]
			dr := b.row - a.row
			dc := b.col - a.col

			for _, sign := range []int{-1, 1} {
				c := point{row: a.row - sign*dc, col: a.col + sign*dr}
				d := point{row: b.row - sign*dc, col: b.col + sign*dr}
				if treeAt[c] && treeAt[d] {
					squares[makeSquareKey(a, b, c, d)] = struct{}{}
				}
			}
		}
	}

	return fmt.Sprintf("%d", len(squares)), nil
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
