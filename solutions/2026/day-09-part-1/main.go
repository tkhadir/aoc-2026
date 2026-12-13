package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	north uint8 = 1 << iota
	east
	south
	west
)

var shapePorts = map[byte]uint8{
	'|': north | south,
	'-': east | west,
	'F': south | east,
	'7': south | west,
	'L': north | east,
	'J': north | west,
}

var printBase = map[byte]int64{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func opposite(direction uint8) uint8 {
	switch direction {
	case north:
		return south
	case east:
		return west
	case south:
		return north
	case west:
		return east
	default:
		return 0
	}
}

func parseBoard(input string) ([]string, error) {
	input = strings.TrimRight(input, "\r\n")
	if input == "" {
		return nil, fmt.Errorf("empty board")
	}

	lines := strings.Split(input, "\n")
	width := -1
	for row, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			return nil, fmt.Errorf("empty row %d", row)
		}
		if width == -1 {
			width = len(line)
		} else if len(line) != width {
			return nil, fmt.Errorf("row %d has width %d; want %d", row, len(line), width)
		}
		for col := 0; col < len(line); col++ {
			switch line[col] {
			case '#', '.', '|', '-', 'F', '7', 'L', 'J':
			default:
				return nil, fmt.Errorf("invalid tile %q at row %d, column %d", line[col], row, col)
			}
		}
		lines[row] = line
	}
	return lines, nil
}

func candidateFits(board []string, row, col int, shape byte) bool {
	height, width := len(board), len(board[0])
	directions := [4]struct {
		direction uint8
		row       int
		col       int
	}{
		{north, row - 1, col},
		{east, row, col + 1},
		{south, row + 1, col},
		{west, row, col - 1},
	}

	shapeDirectionPorts := shapePorts[shape]
	for _, adjacent := range directions {
		connects := shapeDirectionPorts&adjacent.direction != 0
		if adjacent.row < 0 || adjacent.row >= height || adjacent.col < 0 || adjacent.col >= width {
			if connects {
				return false
			}
			continue
		}

		neighbor := board[adjacent.row][adjacent.col]
		switch neighbor {
		case '#':
			if connects {
				return false
			}
		case '.':
			// The neighboring damaged tile can be resolved later.
		default:
			neighborPorts := shapePorts[neighbor]
			neighborConnects := neighborPorts&opposite(adjacent.direction) != 0
			if connects != neighborConnects {
				return false
			}
		}
	}
	return true
}

func solve(input string) (string, error) {
	board, err := parseBoard(input)
	if err != nil {
		return "", err
	}

	height, width := len(board), len(board[0])
	queue := make([][2]int, 0)
	inQueue := make([]bool, height*width)
	for row := range board {
		for col := range board[row] {
			if board[row][col] == '.' {
				index := row*width + col
				queue = append(queue, [2]int{row, col})
				inQueue[index] = true
			}
		}
	}

	for len(queue) > 0 {
		position := queue[0]
		queue = queue[1:]
		row, col := position[0], position[1]
		inQueue[row*width+col] = false
		if board[row][col] != '.' {
			continue
		}

		var unique byte
		candidateCount := 0
		for shape := range shapePorts {
			if candidateFits(board, row, col, shape) {
				unique = shape
				candidateCount++
			}
		}
		if candidateCount != 1 {
			continue
		}
		board[row] = board[row][:col] + string(unique) + board[row][col+1:]

		directions := [][2]int{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}
		for _, direction := range directions {
			nextRow, nextCol := row+direction[0], col+direction[1]
			if nextRow < 0 || nextRow >= height || nextCol < 0 || nextCol >= width {
				continue
			}
			if board[nextRow][nextCol] == '.' {
				index := nextRow*width + nextCol
				if !inQueue[index] {
					queue = append(queue, [2]int{nextRow, nextCol})
					inQueue[index] = true
				}
			}
		}
	}

	var total int64
	const maxInt64 = int64(^uint64(0) >> 1)
	for row := range board {
		for col := range board[row] {
			base, isTrace := printBase[board[row][col]]
			if !isTrace {
				continue
			}
			factor := int64(1 + row + 1000*col)
			if base > maxInt64/factor {
				return "", fmt.Errorf("print-time overflow at row %d, column %d", row, col)
			}
			printTime := base * factor
			if total > maxInt64-printTime {
				return "", fmt.Errorf("print-time overflow")
			}
			total += printTime
		}
	}
	return fmt.Sprintf("%d", total), nil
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
