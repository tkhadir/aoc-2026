package main

import (
	"testing"
)

func TestSolveExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "first example",
			input: `...#..
......
F...F.
L..7..
......
...#..`,
			want: "290521",
		},
		{
			name: "tiny board",
			input: `F-7
|#|
L-J`,
			want: "50104",
		},
		{
			name: "larger board",
			input: `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`,
			want: "1853455",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := solve(test.input)
			if err != nil {
				t.Fatalf("solve() returned error: %v", err)
			}
			if got != test.want {
				t.Fatalf("solve() = %q; want %q", got, test.want)
			}
		})
	}
}

func TestSolveRejectsMalformedBoard(t *testing.T) {
	if _, err := solve("F-7\n|#"); err == nil {
		t.Fatal("solve() accepted a board with rows of different widths")
	}
}
