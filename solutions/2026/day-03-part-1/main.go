package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func parseGrid(input string) ([]string, error) {
	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.TrimSuffix(input, "\n")
	if input == "" {
		return nil, fmt.Errorf("grid is empty")
	}

	rows := strings.Split(input, "\n")
	width := len(rows[0])
	if width == 0 {
		return nil, fmt.Errorf("grid row 1 is empty")
	}

	for r, row := range rows {
		if len(row) == 0 {
			return nil, fmt.Errorf("grid row %d is empty", r+1)
		}
		if len(row) != width {
			return nil, fmt.Errorf("grid row %d has width %d; want %d", r+1, len(row), width)
		}
		for c, ch := range row {
			if ch != '#' && ch != '.' {
				return nil, fmt.Errorf("invalid character %q at row %d, column %d", ch, r+1, c+1)
			}
		}
	}

	return rows, nil
}

func solve(input string) (string, error) {
	grid, err := parseGrid(input)
	if err != nil {
		return "", err
	}

	height := len(grid)
	width := len(grid[0])
	squares := int64(0)

	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			maxSide := height - r
			if width-c < maxSide {
				maxSide = width - c
			}
			for side := 1; side < maxSide; side++ {
				if grid[r][c] == '#' &&
					grid[r][c+side] == '#' &&
					grid[r+side][c] == '#' &&
					grid[r+side][c+side] == '#' {
					squares++
				}
			}
		}
	}

	return strconv.FormatInt(squares, 10), nil
}

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "reading input: %v\n", err)
		os.Exit(1)
	}

	answer, err := solve(string(input))
	if err != nil {
		fmt.Fprintf(os.Stderr, "solving: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(answer)
}
