package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"strings"
)

const (
	up uint8 = 1 << iota
	right
	down
	left
)

const (
	edgeUnknown uint8 = iota
	edgeSelected
	edgeExcluded
)

type edge struct {
	a, b       int
	dirA, dirB uint8
}

func shapeMask(char byte) uint8 {
	switch char {
	case '|':
		return up | down
	case '-':
		return left | right
	case 'F':
		return right | down
	case '7':
		return left | down
	case 'L':
		return up | right
	case 'J':
		return up | left
	default:
		return 0
	}
}

func costForMask(mask uint8) (int64, bool) {
	switch mask {
	case up | down:
		return 2, true
	case left | right:
		return 3, true
	case right | down:
		return 5, true
	case left | down:
		return 7, true
	case up | right:
		return 11, true
	case up | left:
		return 13, true
	default:
		return 0, false
	}
}

func parseBoard(input string) ([]string, error) {
	input = strings.TrimRight(input, "\r\n")
	if input == "" {
		return nil, fmt.Errorf("empty puzzle input")
	}

	rows := strings.Split(input, "\n")
	width := -1
	for r, row := range rows {
		row = strings.TrimSuffix(row, "\r")
		if row == "" {
			return nil, fmt.Errorf("empty row at line %d", r+1)
		}
		if width == -1 {
			width = len(row)
		} else if len(row) != width {
			return nil, fmt.Errorf("row %d has width %d; expected %d", r+1, len(row), width)
		}
		for c := 0; c < len(row); c++ {
			switch row[c] {
			case '#', '.', '|', '-', 'F', '7', 'L', 'J':
			default:
				return nil, fmt.Errorf("invalid tile %q at row %d, column %d", row[c], r+1, c+1)
			}
		}
		rows[r] = row
	}
	return rows, nil
}

func directionIndex(direction uint8) int {
	switch direction {
	case up:
		return 0
	case right:
		return 1
	case down:
		return 2
	default:
		return 3
	}
}

func solve(input string) (string, error) {
	board, err := parseBoard(input)
	if err != nil {
		return "", err
	}
	height, width := len(board), len(board[0])
	cellCount := height * width
	edgeAt := make([][4]int, cellCount)
	for i := range edgeAt {
		for d := range edgeAt[i] {
			edgeAt[i][d] = -1
		}
	}
	edges := make([]edge, 0, 2*cellCount)
	activeCount := 0
	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			if board[r][c] != '#' {
				activeCount++
			}
			a := r*width + c
			if board[r][c] == '#' {
				continue
			}
			if c+1 < width && board[r][c+1] != '#' {
				b := a + 1
				eid := len(edges)
				edges = append(edges, edge{a: a, b: b, dirA: right, dirB: left})
				edgeAt[a][directionIndex(right)] = eid
				edgeAt[b][directionIndex(left)] = eid
			}
			if r+1 < height && board[r+1][c] != '#' {
				b := a + width
				eid := len(edges)
				edges = append(edges, edge{a: a, b: b, dirA: down, dirB: up})
				edgeAt[a][directionIndex(down)] = eid
				edgeAt[b][directionIndex(up)] = eid
			}
		}
	}

	incident := make([][]int, cellCount)
	for eid, e := range edges {
		incident[e.a] = append(incident[e.a], eid)
		incident[e.b] = append(incident[e.b], eid)
	}
	// Shared edge variables enforce both endpoints' connection choices at once.
	initial := make([]uint8, len(edges))
	directions := [...]uint8{up, right, down, left}
	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			char := board[r][c]
			if char == '#' || char == '.' {
				continue
			}
			mask := shapeMask(char)
			cell := r*width + c
			for _, direction := range directions {
				eid := edgeAt[cell][directionIndex(direction)]
				selected := mask&direction != 0
				if eid == -1 {
					if selected {
						return "", fmt.Errorf("trace at row %d, column %d points off the board or into an obstruction", r+1, c+1)
					}
					continue
				}
				value := edgeExcluded
				if selected {
					value = edgeSelected
				}
				if initial[eid] != edgeUnknown && initial[eid] != value {
					return "", fmt.Errorf("inconsistent fixed traces near row %d, column %d", r+1, c+1)
				}
				initial[eid] = value
			}
		}
	}

	var search func([]uint8) ([]uint8, bool)
	search = func(state []uint8) ([]uint8, bool) {
		if !propagateEdges(state, edges, incident, board, width, activeCount) {
			return nil, false
		}

		bestCell, bestNeed, bestOptions, bestSelected := -1, 0, 0, -1
		var bestUnknown []int
		for cell := range cellCount {
			if board[cell/width][cell%width] == '#' {
				continue
			}
			selected, unknown := 0, make([]int, 0, 4)
			for _, eid := range incident[cell] {
				switch state[eid] {
				case edgeSelected:
					selected++
				case edgeUnknown:
					unknown = append(unknown, eid)
				}
			}
			need := 2 - selected
			if len(unknown) == 0 {
				continue
			}
			options := combinations(len(unknown), need)
			if options > 1 && (bestCell == -1 || options < bestOptions ||
				(options == bestOptions && selected > bestSelected)) {
				bestCell, bestNeed, bestOptions, bestSelected = cell, need, options, selected
				bestUnknown = unknown
			}
		}
		if bestCell == -1 {
			return state, true
		}

		limit := 1 << len(bestUnknown)
		for subset := 0; subset < limit; subset++ {
			if bitCount(subset) != bestNeed {
				continue
			}
			next := append([]uint8(nil), state...)
			for i, eid := range bestUnknown {
				next[eid] = edgeExcluded
				if subset&(1<<i) != 0 {
					next[eid] = edgeSelected
				}
			}
			if result, ok := search(next); ok {
				return result, true
			}
		}
		return nil, false
	}

	result, ok := search(initial)
	if !ok {
		return "", fmt.Errorf("no fully repaired trace loop exists")
	}

	var total int64
	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			if board[r][c] == '#' {
				continue
			}
			cell := r*width + c
			var mask uint8
			for _, eid := range incident[cell] {
				if result[eid] != edgeSelected {
					continue
				}
				e := edges[eid]
				if e.a == cell {
					mask |= e.dirA
				} else {
					mask |= e.dirB
				}
			}
			cost, exists := costForMask(mask)
			if !exists {
				return "", fmt.Errorf("internal error: invalid trace at row %d, column %d", r+1, c+1)
			}
			factor := int64(1 + r + 1000*c)
			if factor > math.MaxInt64/cost {
				return "", fmt.Errorf("print time overflow")
			}
			printTime := cost * factor
			if total > math.MaxInt64-printTime {
				return "", fmt.Errorf("print time overflow")
			}
			total += printTime
		}
	}
	return fmt.Sprintf("%d", total), nil
}

func combinations(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	result := 1
	for i := 1; i <= k; i++ {
		result = result * (n - k + i) / i
	}
	return result
}

func bitCount(v int) int {
	count := 0
	for v != 0 {
		count++
		v &= v - 1
	}
	return count
}

func propagateEdges(state []uint8, edges []edge, incident [][]int, board []string, width, activeCount int) bool {
	inQueue := make([]bool, len(incident))
	queue := make([]int, 0, len(incident))
	for cell := range incident {
		if board[cell/width][cell%width] != '#' {
			queue = append(queue, cell)
			inQueue[cell] = true
		}
	}

	for head := 0; head < len(queue); head++ {
		cell := queue[head]
		inQueue[cell] = false
		selected, unknown := 0, 0
		for _, eid := range incident[cell] {
			switch state[eid] {
			case edgeSelected:
				selected++
			case edgeUnknown:
				unknown++
			}
		}
		need := 2 - selected
		if need < 0 || unknown < need {
			return false
		}
		for _, eid := range incident[cell] {
			if state[eid] != edgeUnknown {
				continue
			}
			if need != 0 && unknown != need {
				continue
			}
			value := edgeExcluded
			if need != 0 {
				value = edgeSelected
			}
			state[eid] = value
			e := edges[eid]
			for _, neighbor := range [...]int{e.a, e.b} {
				if !inQueue[neighbor] {
					queue = append(queue, neighbor)
					inQueue[neighbor] = true
				}
			}
			break
		}
	}

	selectedEdges := 0
	parent := make([]int, len(incident))
	size := make([]int, len(incident))
	for i := range parent {
		parent[i], size[i] = i, 1
	}
	var find func(int) int
	find = func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	cycle := false
	for eid, e := range edges {
		if state[eid] != edgeSelected {
			continue
		}
		selectedEdges++
		a, b := find(e.a), find(e.b)
		if a == b {
			cycle = true
			continue
		}
		if size[a] < size[b] {
			a, b = b, a
		}
		parent[b] = a
		size[a] += size[b]
	}
	if cycle {
		// A proper subtour cannot be joined to the remaining cells.
		if selectedEdges != activeCount {
			return false
		}
		root := -1
		for cell := range incident {
			if board[cell/width][cell%width] == '#' {
				continue
			}
			current := find(cell)
			if root == -1 {
				root = current
			} else if current != root {
				return false
			}
		}
		return true
	}

	start := -1
	for cell := range incident {
		if board[cell/width][cell%width] != '#' {
			start = cell
			break
		}
	}
	if start == -1 {
		return false
	}
	visited := make([]bool, len(incident))
	queue = []int{start}
	visited[start] = true
	for head := 0; head < len(queue); head++ {
		cell := queue[head]
		for _, eid := range incident[cell] {
			if state[eid] == edgeExcluded {
				continue
			}
			e := edges[eid]
			neighbor := e.a
			if neighbor == cell {
				neighbor = e.b
			}
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}
	for cell := range incident {
		if board[cell/width][cell%width] != '#' && !visited[cell] {
			return false
		}
	}
	return true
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
