package main

import "testing"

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
	got, err := solve(exampleInput)
	if err != nil {
		t.Fatalf("solve(exampleInput) error = %v", err)
	}
	if got != "19472200" {
		t.Fatalf("solve(exampleInput) = %q, want %q", got, "19472200")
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
