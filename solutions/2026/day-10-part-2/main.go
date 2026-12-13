package main

import (
	"container/heap"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

type region struct {
	width    int
	height   int
	walkable []bool
	shelters []int
	robots   []int
}

type searchState struct {
	key       string
	positions []int
	g         int
	h         int
}

type stateHeap []searchState

func (h stateHeap) Len() int { return len(h) }
func (h stateHeap) Less(i, j int) bool {
	fi, fj := h[i].g+h[i].h, h[j].g+h[j].h
	if fi != fj {
		return fi < fj
	}
	if h[i].h != h[j].h {
		return h[i].h < h[j].h
	}
	return h[i].g < h[j].g
}
func (h stateHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *stateHeap) Push(x any)   { *h = append(*h, x.(searchState)) }
func (h *stateHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func parseRegions(input string) ([]region, error) {
	lines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	regions := make([]region, 0)
	start := -1

	for i := 0; i <= len(lines); i++ {
		blank := i == len(lines) || strings.TrimSpace(lines[i]) == ""
		if !blank {
			if start == -1 {
				start = i
			}
			continue
		}
		if start == -1 {
			continue
		}
		r, err := parseRegion(lines[start:i])
		if err != nil {
			return nil, fmt.Errorf("region %d: %w", len(regions)+1, err)
		}
		regions = append(regions, r)
		start = -1
	}
	if len(regions) == 0 {
		return nil, errors.New("input contains no regions")
	}
	return regions, nil
}

func parseRegion(lines []string) (region, error) {
	if len(lines) == 0 {
		return region{}, errors.New("empty region")
	}
	width := len(lines[0])
	if width == 0 {
		return region{}, errors.New("empty region row")
	}
	r := region{
		width:    width,
		height:   len(lines),
		walkable: make([]bool, width*len(lines)),
	}
	for y, line := range lines {
		if len(line) != width {
			return region{}, fmt.Errorf("row %d has width %d, want %d", y+1, len(line), width)
		}
		for x, ch := range line {
			pos := y*width + x
			switch ch {
			case '#':
				r.walkable[pos] = false
			case '.', '@', 'S':
				r.walkable[pos] = true
				if ch == '@' {
					r.robots = append(r.robots, pos)
				}
				if ch == 'S' {
					r.shelters = append(r.shelters, pos)
				}
			default:
				return region{}, fmt.Errorf("invalid character %q at row %d, column %d", ch, y+1, x+1)
			}
		}
	}
	sort.Ints(r.robots)
	if len(r.robots) == 0 {
		return region{}, errors.New("region has no robots")
	}
	if len(r.shelters) < len(r.robots) {
		return region{}, fmt.Errorf("region has %d robots but only %d shelters", len(r.robots), len(r.shelters))
	}
	if len(r.shelters) != len(r.robots) {
		return region{}, fmt.Errorf("region has %d robots and %d shelters", len(r.robots), len(r.shelters))
	}
	return r, nil
}

func encodePositions(positions []int) string {
	b := make([]byte, 4*len(positions))
	for i, pos := range positions {
		binary.LittleEndian.PutUint32(b[4*i:], uint32(pos))
	}
	return string(b)
}

func shortestToShelters(r region) [][]int {
	cellCount := r.width * r.height
	dist := make([][]int, cellCount)
	inf := cellCount + 1

	for i := range dist {
		dist[i] = make([]int, len(r.shelters))
		for j := range dist[i] {
			dist[i][j] = inf
		}
	}
	for s, shelter := range r.shelters {
		queue := []int{shelter}
		dist[shelter][s] = 0
		for head := 0; head < len(queue); head++ {
			pos := queue[head]
			d := dist[pos][s] + 1
			y, x := pos/r.width, pos%r.width
			for _, next := range neighbors(r, y, x) {
				if dist[next][s] == inf {
					dist[next][s] = d
					queue = append(queue, next)
				}
			}
		}
	}
	return dist
}

func neighbors(r region, y, x int) []int {
	result := make([]int, 0, 4)
	if y > 0 {
		p := (y-1)*r.width + x
		if r.walkable[p] {
			result = append(result, p)
		}
	}
	if y+1 < r.height {
		p := (y+1)*r.width + x
		if r.walkable[p] {
			result = append(result, p)
		}
	}
	if x > 0 {
		p := y*r.width + x - 1
		if r.walkable[p] {
			result = append(result, p)
		}
	}
	if x+1 < r.width {
		p := y*r.width + x + 1
		if r.walkable[p] {
			result = append(result, p)
		}
	}
	return result
}

func heuristic(positions []int, distances [][]int) (int, bool) {
	maxDistance := 0
	inf := len(distances) + 1
	for _, pos := range positions {
		best := inf
		for _, d := range distances[pos] {
			if d < best {
				best = d
			}
		}
		if best == inf {
			return 0, false
		}
		if best > maxDistance {
			maxDistance = best
		}
	}
	return maxDistance, true
}

func minimumInstructions(r region) (int, error) {
	if len(r.robots) == 0 {
		return 0, nil
	}
	distances := shortestToShelters(r)

	start := append([]int(nil), r.robots...)
	sort.Ints(start)
	startH, possible := heuristic(start, distances)
	if !possible {
		return 0, errors.New("a robot cannot reach any shelter")
	}

	shelterSet := make(map[int]bool, len(r.shelters))
	for _, s := range r.shelters {
		shelterSet[s] = true
	}

	goal := func(positions []int) bool {
		for _, pos := range positions {
			if !shelterSet[pos] {
				return false
			}
		}
		seen := make(map[int]bool, len(positions))
		for _, pos := range positions {
			if seen[pos] {
				return false
			}
			seen[pos] = true
		}
		return true
	}

	startKey := encodePositions(start)
	best := map[string]int{startKey: 0}
	pq := &stateHeap{}
	heap.Init(pq)
	heap.Push(pq, searchState{key: startKey, positions: start, g: 0, h: startH})

	for pq.Len() > 0 {
		current := heap.Pop(pq).(searchState)
		if known, ok := best[current.key]; !ok || known != current.g {
			continue
		}
		if goal(current.positions) {
			return current.g, nil
		}

		for direction := 0; direction < 4; direction++ {
			next := make([]int, len(current.positions))
			valid := true
			occupied := make(map[int]bool, len(next))
			for i, pos := range current.positions {
				y, x := pos/r.width, pos%r.width
				switch direction {
				case 0:
					if y > 0 {
						pos = (y-1)*r.width + x
					}
				case 1:
					if y+1 < r.height {
						pos = (y+1)*r.width + x
					}
				case 2:
					if x > 0 {
						pos = y*r.width + x - 1
					}
				case 3:
					if x+1 < r.width {
						pos = y*r.width + x + 1
					}
				}
				if !r.walkable[pos] {
					pos = current.positions[i]
				}
				if occupied[pos] {
					valid = false
					break
				}
				occupied[pos] = true
				next[i] = pos
			}
			if !valid {
				continue
			}
			sort.Ints(next)
			nextKey := encodePositions(next)
			ng := current.g + 1
			if old, ok := best[nextKey]; ok && old <= ng {
				continue
			}
			nextH, possible := heuristic(next, distances)
			if !possible {
				continue
			}
			best[nextKey] = ng
			heap.Push(pq, searchState{key: nextKey, positions: next, g: ng, h: nextH})
		}
	}
	return 0, errors.New("region has no solution")
}

func solve(input string) (string, error) {
	regions, err := parseRegions(input)
	if err != nil {
		return "", err
	}

	product := int64(1)
	for i, r := range regions {
		n, err := minimumInstructions(r)
		if err != nil {
			return "", fmt.Errorf("region %d: %w", i+1, err)
		}
		if n > 0 && product > (int64(^uint64(0)>>1))/int64(n) {
			return "", errors.New("answer overflows int64")
		}
		product *= int64(n)
	}
	return fmt.Sprintf("%d", product), nil
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	answer, err := solve(string(data))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(answer)
}
