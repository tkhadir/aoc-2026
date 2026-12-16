package main

import (
	"container/heap"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

const (
	roomSide       = 5
	expansionDepth = 8
	north          = 0
	east           = 1
	south          = 2
	west           = 3
)

type room struct {
	recursive [roomSide * roomSide]byte
	mundane   [roomSide * roomSide]byte
}

type distances [4][4]int64

type edge struct {
	to   int
	cost int64
}

type queueItem struct {
	node int
	dist int64
}

type priorityQueue []queueItem

func (q priorityQueue) Len() int           { return len(q) }
func (q priorityQueue) Less(i, j int) bool { return q[i].dist < q[j].dist }
func (q priorityQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *priorityQueue) Push(value any)    { *q = append(*q, value.(queueItem)) }
func (q *priorityQueue) Pop() any {
	old := *q
	item := old[len(old)-1]
	*q = old[:len(old)-1]
	return item
}

var doorPosition = [4][2]int{
	{2, 0},
	{4, 2},
	{2, 4},
	{0, 2},
}

func parseInput(input string) (map[byte]room, error) {
	lines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	rooms := make(map[byte]room)

	for line := 0; line < len(lines); {
		header := strings.TrimSpace(lines[line])
		if header == "" {
			line++
			continue
		}
		if !strings.HasPrefix(header, `Room "`) || !strings.HasSuffix(header, `":`) {
			return nil, fmt.Errorf("line %d: invalid room header", line+1)
		}
		nameText := strings.TrimSuffix(strings.TrimPrefix(header, `Room "`), `":`)
		if len(nameText) != 1 {
			return nil, fmt.Errorf("line %d: room name must be one character", line+1)
		}
		name := nameText[0]
		if _, exists := rooms[name]; exists {
			return nil, fmt.Errorf("line %d: duplicate room %q", line+1, name)
		}
		line++

		recursive, nextLine, err := readGrid(lines, line, false)
		if err != nil {
			return nil, fmt.Errorf("room %q recursive map: %w", name, err)
		}
		mundane, nextLine, err := readGrid(lines, nextLine, true)
		if err != nil {
			return nil, fmt.Errorf("room %q mundane map: %w", name, err)
		}
		rooms[name] = room{recursive: recursive, mundane: mundane}
		line = nextLine
	}

	if _, ok := rooms['T']; !ok {
		return nil, errors.New(`missing room "T"`)
	}
	for name, current := range rooms {
		for _, child := range current.recursive {
			if _, ok := rooms[child]; !ok {
				return nil, fmt.Errorf("room %q references undefined room %q", name, child)
			}
		}
	}
	return rooms, nil
}

func readGrid(lines []string, start int, mundane bool) ([roomSide * roomSide]byte, int, error) {
	var grid [roomSide * roomSide]byte
	for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	if start+roomSide > len(lines) {
		return grid, start, errors.New("not enough rows")
	}
	for row := 0; row < roomSide; row++ {
		text := strings.TrimSpace(lines[start+row])
		if len(text) != roomSide {
			return grid, start, fmt.Errorf("row %d has length %d; want %d", row+1, len(text), roomSide)
		}
		for col := 0; col < roomSide; col++ {
			cell := text[col]
			if mundane {
				if cell != '#' && cell != '.' {
					return grid, start, fmt.Errorf("invalid mundane cell %q", cell)
				}
			}
			grid[row*roomSide+col] = cell
		}
	}
	return grid, start + roomSide, nil
}

func mundaneDistances(r room, name byte) (distances, error) {
	const unreachable = int64(-1)
	var result distances
	for from := range result {
		for to := range result[from] {
			result[from][to] = unreachable
		}
		result[from][from] = 0
	}

	for from, door := range doorPosition {
		start := door[1]*roomSide + door[0]
		if r.mundane[start] != '.' {
			return result, fmt.Errorf("room %q has no floor at its door %d", name, from)
		}

		var cellDistance [roomSide * roomSide]int64
		for i := range cellDistance {
			cellDistance[i] = unreachable
		}
		cellDistance[start] = 0
		queue := []int{start}
		for head := 0; head < len(queue); head++ {
			position := queue[head]
			row, col := position/roomSide, position%roomSide
			neighbors := [4][2]int{{row - 1, col}, {row + 1, col}, {row, col - 1}, {row, col + 1}}
			for _, next := range neighbors {
				if next[0] < 0 || next[0] >= roomSide || next[1] < 0 || next[1] >= roomSide {
					continue
				}
				nextPosition := next[0]*roomSide + next[1]
				if r.mundane[nextPosition] != '.' || cellDistance[nextPosition] >= 0 {
					continue
				}
				cellDistance[nextPosition] = cellDistance[position] + 1
				queue = append(queue, nextPosition)
			}
		}
		for to, target := range doorPosition {
			result[from][to] = cellDistance[target[1]*roomSide+target[0]]
		}
	}
	return result, nil
}

func shortestDistances(graph [][]edge, sources []int) []int64 {
	const infinity = int64(math.MaxInt64)
	distance := make([]int64, len(graph))
	for i := range distance {
		distance[i] = infinity
	}
	queue := &priorityQueue{}
	heap.Init(queue)
	for _, source := range sources {
		distance[source] = 0
		heap.Push(queue, queueItem{node: source})
	}

	for queue.Len() > 0 {
		current := heap.Pop(queue).(queueItem)
		if current.dist != distance[current.node] {
			continue
		}
		for _, next := range graph[current.node] {
			candidate := current.dist + next.cost
			if candidate < distance[next.to] {
				distance[next.to] = candidate
				heap.Push(queue, queueItem{node: next.to, dist: candidate})
			}
		}
	}
	return distance
}

func addEdge(graph [][]edge, from, to int, cost int64) {
	graph[from] = append(graph[from], edge{to: to, cost: cost})
}

// Summarizing each expansion by its door-to-door distances avoids building its full map.
func recursiveDistances(r room, children map[byte]distances) (distances, error) {
	const portsPerRoom = 4
	nodeCount := roomSide * roomSide * portsPerRoom
	graph := make([][]edge, nodeCount)

	for cell, name := range r.recursive {
		child, ok := children[name]
		if !ok {
			return distances{}, fmt.Errorf("missing distances for room %q", name)
		}
		for from := 0; from < portsPerRoom; from++ {
			for to := 0; to < portsPerRoom; to++ {
				cost := child[from][to]
				if cost < 0 {
					continue
				}
				addEdge(graph, cell*portsPerRoom+from, cell*portsPerRoom+to, cost)
			}
		}
	}

	for row := 0; row < roomSide; row++ {
		for col := 0; col < roomSide; col++ {
			cell := row*roomSide + col
			if col+1 < roomSide {
				eastPort, westPort := cell*portsPerRoom+east, (cell+1)*portsPerRoom+west
				addEdge(graph, eastPort, westPort, 1)
				addEdge(graph, westPort, eastPort, 1)
			}
			if row+1 < roomSide {
				southPort, northPort := cell*portsPerRoom+south, (cell+roomSide)*portsPerRoom+north
				addEdge(graph, southPort, northPort, 1)
				addEdge(graph, northPort, southPort, 1)
			}
		}
	}

	const infinity = int64(math.MaxInt64)
	var result distances
	for from := range result {
		for to := range result[from] {
			result[from][to] = -1
		}
		sources := make([]int, 0, roomSide)
		for i := 0; i < roomSide; i++ {
			cell := 0
			switch from {
			case north:
				cell = i
			case east:
				cell = i*roomSide + roomSide - 1
			case south:
				cell = (roomSide-1)*roomSide + i
			case west:
				cell = i * roomSide
			}
			sources = append(sources, cell*portsPerRoom+from)
		}

		distance := shortestDistances(graph, sources)
		for to := range result[from] {
			for i := 0; i < roomSide; i++ {
				cell := 0
				switch to {
				case north:
					cell = i
				case east:
					cell = i*roomSide + roomSide - 1
				case south:
					cell = (roomSide-1)*roomSide + i
				case west:
					cell = i * roomSide
				}
				value := distance[cell*portsPerRoom+to]
				if value != infinity && (result[from][to] < 0 || value < result[from][to]) {
					result[from][to] = value
				}
			}
		}
	}
	return result, nil
}

func solve(input string) (string, error) {
	return solveWithExpansions(input, expansionDepth)
}

func solveWithExpansions(input string, expansions int) (string, error) {
	if expansions < 0 {
		return "", errors.New("expansion depth must be non-negative")
	}
	rooms, err := parseInput(input)
	if err != nil {
		return "", err
	}

	current := make(map[byte]distances, len(rooms))
	for name, r := range rooms {
		current[name], err = mundaneDistances(r, name)
		if err != nil {
			return "", err
		}
	}
	for depth := 0; depth <= expansions; depth++ {
		next := make(map[byte]distances, len(rooms))
		for name, r := range rooms {
			next[name], err = recursiveDistances(r, current)
			if err != nil {
				return "", fmt.Errorf("expansion depth %d, room %q: %w", depth+1, name, err)
			}
		}
		current = next
	}

	answer := current['T'][west][east]
	if answer < 0 {
		return "", errors.New("no path from the leftmost to rightmost side")
	}
	return strconv.FormatInt(answer, 10), nil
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
