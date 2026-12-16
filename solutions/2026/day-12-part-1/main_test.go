package main

import (
	"strconv"
	"strings"
	"testing"
)

const exampleInput = `Room "T":
92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##

Room "t":
t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##

Room "9":
92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##

Room "2":
92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##
`

func TestSolveExample(t *testing.T) {
	tests := []struct {
		name       string
		expansions int
		want       string
	}{
		{name: "no recursive expansions", expansions: 0, want: "40"},
		{name: "eight recursive expansions", expansions: expansionDepth, want: "19472200"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := solveWithExpansions(exampleInput, tt.expansions)
			if err != nil {
				t.Fatalf("solveWithExpansions() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("solveWithExpansions() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSolveLargeRoomWithoutExpansion(t *testing.T) {
	const side = 19
	var input strings.Builder
	input.WriteString(`Room "T":` + "\n")
	recursiveRow := strings.Repeat("T", side)
	for row := 0; row < side; row++ {
		input.WriteString(recursiveRow + "\n")
	}
	input.WriteByte('\n')
	for row := 0; row < side; row++ {
		line := []byte(strings.Repeat("#", side))
		if row == side/2 {
			for col := range line {
				line[col] = '.'
			}
		} else {
			line[side/2] = '.'
		}
		input.Write(line)
		input.WriteByte('\n')
	}

	got, err := solveWithExpansions(input.String(), expansionDepth)
	if err != nil {
		t.Fatalf("solveWithExpansions() error = %v", err)
	}
	width := int64(1)
	for level := 0; level < expansionDepth+2; level++ {
		width *= side
	}
	want := strconv.FormatInt(width-1, 10)
	if got != want {
		t.Fatalf("solveWithExpansions() = %s, want %s", got, want)
	}
}

func TestUniformCrossDistanceUnequalSides(t *testing.T) {
	tests := []struct {
		name          string
		recursiveSide int
		mundaneSide   int
		expansions    int
		want          string
	}{
		{name: "unequal recursive and mundane sides", recursiveSide: 3, mundaneSide: 5, expansions: 0, want: "14"},
		{name: "recursive side one", recursiveSide: 1, mundaneSide: 5, expansions: 8, want: "4"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var input strings.Builder
			input.WriteString(`Room "T":` + "\n")
			recursiveRow := strings.Repeat("T", tt.recursiveSide)
			for row := 0; row < tt.recursiveSide; row++ {
				input.WriteString(recursiveRow + "\n")
			}
			input.WriteByte('\n')
			for row := 0; row < tt.mundaneSide; row++ {
				line := []byte(strings.Repeat("#", tt.mundaneSide))
				center := tt.mundaneSide / 2
				if row == center {
					for col := range line {
						line[col] = '.'
					}
				} else {
					line[center] = '.'
				}
				input.Write(line)
				input.WriteByte('\n')
			}

			got, err := solveWithExpansions(input.String(), tt.expansions)
			if err != nil {
				t.Fatalf("solveWithExpansions() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("solveWithExpansions() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestSolveMatchesExplicitExpansion(t *testing.T) {
	rooms, err := parseInput(exampleInput)
	if err != nil {
		t.Fatal(err)
	}

	for _, expansions := range []int{0, 1, 2} {
		got, err := solveWithExpansions(exampleInput, expansions)
		if err != nil {
			t.Fatalf("expansions %d: solveWithExpansions() error = %v", expansions, err)
		}
		grid := explicitRoomMap(rooms, 'T', expansions+1)
		want := explicitShortestPath(grid)
		if got != strconv.Itoa(want) {
			t.Fatalf("expansions %d: got %s; explicit map gives %d", expansions, got, want)
		}
	}
}

func TestUnreachableIntermediateRoomIsNotFatal(t *testing.T) {
	rooms, err := parseInput(exampleInput)
	if err != nil {
		t.Fatal(err)
	}
	leaves := make(map[byte]distances, len(rooms))
	for name, r := range rooms {
		leaves[name], err = mundaneDistances(r, name)
		if err != nil {
			t.Fatal(err)
		}
	}
	got, err := recursiveDistances(rooms['t'], leaves)
	if err != nil {
		t.Fatalf("recursiveDistances() error = %v", err)
	}
	if got[west][east] >= 0 {
		t.Fatalf("room t west-to-east distance = %d, want unreachable", got[west][east])
	}
}

func TestRoomSummariesMatchExplicitMaps(t *testing.T) {
	rooms, err := parseInput(exampleInput)
	if err != nil {
		t.Fatal(err)
	}
	summaries := make(map[byte]distances, len(rooms))
	for name, r := range rooms {
		summaries[name], err = mundaneDistances(r, name)
		if err != nil {
			t.Fatal(err)
		}
	}

	for depth := 1; depth <= 2; depth++ {
		next := make(map[byte]distances, len(rooms))
		for name, r := range rooms {
			next[name], err = recursiveDistances(r, summaries)
			if err != nil {
				t.Fatalf("room %q at depth %d: %v", name, depth, err)
			}
			want := explicitBoundaryDistances(explicitRoomMap(rooms, name, depth))
			if next[name] != want {
				t.Errorf("room %q at depth %d summary = %v, explicit map gives %v", name, depth, next[name], want)
			}
		}
		summaries = next
	}
}

func TestSolveRejectsMissingRoom(t *testing.T) {
	input := `Room "T":
XXXXX
XXXXX
XXXXX
XXXXX
XXXXX

##.##
##.##
##.##
##.##
##.##
`
	if _, err := solve(input); err == nil {
		t.Fatal("solve() error = nil, want undefined room error")
	}
}

func explicitRoomMap(rooms map[byte]room, name byte, depth int) [][]byte {
	if depth == 0 {
		current := rooms[name]
		grid := make([][]byte, current.mundaneSide)
		for row := range grid {
			grid[row] = append([]byte(nil), current.mundane[row*current.mundaneSide:(row+1)*current.mundaneSide]...)
		}
		return grid
	}

	current := rooms[name]
	side := current.recursiveSide
	children := make([][][]byte, len(current.recursive))
	childSize := 0
	for cell, childName := range current.recursive {
		children[cell] = explicitRoomMap(rooms, childName, depth-1)
		childSize = len(children[cell])
	}
	size := side * childSize
	grid := make([][]byte, size)
	for row := range grid {
		grid[row] = make([]byte, size)
	}
	for cell, child := range children {
		blockRow, blockCol := cell/side, cell%side
		for row := range child {
			copy(grid[blockRow*childSize+row][blockCol*childSize:], child[row])
		}
	}
	return grid
}

func explicitShortestPath(grid [][]byte) int {
	const unreachable = -1
	size := len(grid)
	distance := make([]int, size*size)
	for i := range distance {
		distance[i] = unreachable
	}
	queue := make([]int, 0, size*size)
	for row := 0; row < size; row++ {
		if grid[row][0] == '.' {
			position := row * size
			distance[position] = 0
			queue = append(queue, position)
		}
	}
	dx := [4]int{-1, 1, 0, 0}
	dy := [4]int{0, 0, -1, 1}
	for head := 0; head < len(queue); head++ {
		position := queue[head]
		row, col := position/size, position%size
		if col == size-1 {
			return distance[position]
		}
		for direction := range dx {
			nextRow, nextCol := row+dy[direction], col+dx[direction]
			if nextRow < 0 || nextRow >= size || nextCol < 0 || nextCol >= size {
				continue
			}
			next := nextRow*size + nextCol
			if grid[nextRow][nextCol] != '.' || distance[next] != unreachable {
				continue
			}
			distance[next] = distance[position] + 1
			queue = append(queue, next)
		}
	}
	return unreachable
}

func explicitBoundaryDistances(grid [][]byte) distances {
	size := len(grid)
	var result distances
	for from := range result {
		for to := range result[from] {
			result[from][to] = -1
		}
		result[from][from] = 0
		sources := make([]int, 0, size)
		for position := 0; position < size; position++ {
			row, col := boundaryPosition(from, position, size)
			if grid[row][col] == '.' {
				sources = append(sources, row*size+col)
			}
		}
		if len(sources) == 0 {
			continue
		}
		cellDistance := make([]int, size*size)
		for i := range cellDistance {
			cellDistance[i] = -1
		}
		queue := append([]int(nil), sources...)
		for _, source := range sources {
			cellDistance[source] = 0
		}
		dx := [4]int{0, 1, 0, -1}
		dy := [4]int{-1, 0, 1, 0}
		for head := 0; head < len(queue); head++ {
			cell := queue[head]
			row, col := cell/size, cell%size
			for direction := range dx {
				nextRow, nextCol := row+dy[direction], col+dx[direction]
				if nextRow < 0 || nextRow >= size || nextCol < 0 || nextCol >= size {
					continue
				}
				next := nextRow*size + nextCol
				if grid[nextRow][nextCol] != '.' || cellDistance[next] >= 0 {
					continue
				}
				cellDistance[next] = cellDistance[cell] + 1
				queue = append(queue, next)
			}
		}
		for to := range result[from] {
			best := -1
			for position := 0; position < size; position++ {
				row, col := boundaryPosition(to, position, size)
				if grid[row][col] == '.' {
					distance := cellDistance[row*size+col]
					if distance >= 0 && (best < 0 || distance < best) {
						best = distance
					}
				}
			}
			result[from][to] = int64(best)
		}
	}
	return result
}

func boundaryPosition(side, position, size int) (row, col int) {
	switch side {
	case north:
		return 0, position
	case east:
		return position, size - 1
	case south:
		return size - 1, position
	default:
		return position, 0
	}
}
