package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

const infiniteCost int64 = 1 << 60

type region struct {
	height   int
	width    int
	walk     []bool
	robots   []int
	shelter  []bool
	shelters []int
}

func parseRegions(input string) ([]region, error) {
	lines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	var regions []region
	var current []string

	for _, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" {
			if len(current) > 0 {
				parsed, err := parseRegion(current)
				if err != nil {
					return nil, err
				}
				regions = append(regions, parsed)
				current = nil
			}
			continue
		}
		current = append(current, line)
	}
	if len(current) > 0 {
		parsed, err := parseRegion(current)
		if err != nil {
			return nil, err
		}
		regions = append(regions, parsed)
	}
	if len(regions) == 0 {
		return nil, fmt.Errorf("input contains no regions")
	}
	return regions, nil
}

func parseRegion(lines []string) (region, error) {
	height := len(lines)
	width := len(lines[0])
	if width == 0 {
		return region{}, fmt.Errorf("region has an empty row")
	}

	r := region{
		height:  height,
		width:   width,
		walk:    make([]bool, height*width),
		shelter: make([]bool, height*width),
	}

	for row, line := range lines {
		if len(line) != width {
			return region{}, fmt.Errorf("region row %d has width %d; want %d", row+1, len(line), width)
		}
		for col, ch := range line {
			position := row*width + col
			switch ch {
			case '#':
			case '.', '@':
				r.walk[position] = true
				if ch == '@' {
					r.robots = append(r.robots, position)
				}
			case 'S':
				r.walk[position] = true
				r.shelter[position] = true
				r.shelters = append(r.shelters, position)
			default:
				return region{}, fmt.Errorf("invalid region character %q at row %d, column %d", ch, row+1, col+1)
			}
		}
	}
	if len(r.robots) != len(r.shelters) {
		return region{}, fmt.Errorf("region has %d robots but %d shelters", len(r.robots), len(r.shelters))
	}
	if len(r.robots) == 0 {
		return region{}, fmt.Errorf("region has no robots")
	}
	sort.Ints(r.robots)
	sort.Ints(r.shelters)
	return r, nil
}

func minimumInstructions(r region) (int64, error) {
	distances := make([][]int64, len(r.shelters))
	for shelterIndex, shelter := range r.shelters {
		distances[shelterIndex] = shortestDistances(r, shelter)
	}

	// Any valid plan assigns each robot to a distinct shelter. The minimum
	// assignment over shortest-path distances can be found in polynomial time.
	minimum := minimumMatchingCost(r.robots, distances)
	if minimum == infiniteCost {
		return 0, fmt.Errorf("region has no way to place all robots in shelters")
	}
	return minimum, nil
}

func shortestDistances(r region, start int) []int64 {
	distances := make([]int64, r.height*r.width)
	for i := range distances {
		distances[i] = infiniteCost
	}
	distances[start] = 0
	queue := []int{start}
	for head := 0; head < len(queue); head++ {
		position := queue[head]
		row, col := position/r.width, position%r.width
		neighbors := [4]int{-1, -1, -1, -1}
		count := 0
		if row > 0 {
			neighbors[count] = position - r.width
			count++
		}
		if row+1 < r.height {
			neighbors[count] = position + r.width
			count++
		}
		if col > 0 {
			neighbors[count] = position - 1
			count++
		}
		if col+1 < r.width {
			neighbors[count] = position + 1
			count++
		}
		for _, neighbor := range neighbors[:count] {
			if r.walk[neighbor] && distances[neighbor] == infiniteCost {
				distances[neighbor] = distances[position] + 1
				queue = append(queue, neighbor)
			}
		}
	}
	return distances
}

func minimumMatchingCost(positions []int, distances [][]int64) int64 {
	n := len(positions)
	u := make([]int64, n+1)
	v := make([]int64, n+1)
	matchedRobot := make([]int, n+1)
	previousShelter := make([]int, n+1)

	for robot := 1; robot <= n; robot++ {
		matchedRobot[0] = robot
		minCost := make([]int64, n+1)
		for shelter := 1; shelter <= n; shelter++ {
			minCost[shelter] = infiniteCost
		}
		used := make([]bool, n+1)
		shelter := 0

		for {
			used[shelter] = true
			currentRobot := matchedRobot[shelter]
			delta := infiniteCost
			nextShelter := 0
			for candidate := 1; candidate <= n; candidate++ {
				if used[candidate] {
					continue
				}
				distance := distances[candidate-1][positions[currentRobot-1]]
				if distance != infiniteCost {
					reduced := distance - u[currentRobot] - v[candidate]
					if reduced < minCost[candidate] {
						minCost[candidate] = reduced
						previousShelter[candidate] = shelter
					}
				}
				if minCost[candidate] < delta {
					delta = minCost[candidate]
					nextShelter = candidate
				}
			}
			if delta == infiniteCost {
				return infiniteCost
			}
			for candidate := 0; candidate <= n; candidate++ {
				if used[candidate] {
					u[matchedRobot[candidate]] += delta
					v[candidate] -= delta
				} else if minCost[candidate] != infiniteCost {
					minCost[candidate] -= delta
				}
			}
			shelter = nextShelter
			if matchedRobot[shelter] == 0 {
				break
			}
		}

		for shelter != 0 {
			previous := previousShelter[shelter]
			matchedRobot[shelter] = matchedRobot[previous]
			shelter = previous
		}
	}

	total := int64(0)
	for shelter := 1; shelter <= n; shelter++ {
		distance := distances[shelter-1][positions[matchedRobot[shelter]-1]]
		if distance == infiniteCost || total > infiniteCost-distance {
			return infiniteCost
		}
		total += distance
	}
	return total
}

func solve(input string) (string, error) {
	regions, err := parseRegions(input)
	if err != nil {
		return "", err
	}

	product := int64(1)
	for index, r := range regions {
		minimum, err := minimumInstructions(r)
		if err != nil {
			return "", fmt.Errorf("region %d: %w", index+1, err)
		}
		if minimum > 0 && product > (1<<63-1)/minimum {
			return "", fmt.Errorf("region product exceeds 64-bit integer range")
		}
		product *= minimum
	}
	return fmt.Sprintf("%d", product), nil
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
