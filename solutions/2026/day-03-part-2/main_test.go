package main

import "testing"

func TestSolveExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "single square axis aligned",
			input: "#...#\n" +
				".....\n" +
				".....\n" +
				".....\n" +
				"#...#\n",
			want: "1",
		},
		{
			name: "single square diagonal",
			input: ".#...\n" +
				"....#\n" +
				".....\n" +
				"#....\n" +
				"...#.\n",
			want: "1",
		},
		{
			name: "single diamond",
			input: "..#..\n" +
				".....\n" +
				"#...#\n" +
				".....\n" +
				"..#..\n",
			want: "1",
		},
		{
			name: "single square with larger rotated pattern",
			input: "....#..\n" +
				".......\n" +
				"#......\n" +
				".......\n" +
				"......#\n" +
				".......\n" +
				"..#....\n",
			want: "1",
		},
		{
			name: "one example with five squares",
			input: "#.###\n" +
				".##.#\n" +
				"##.##\n" +
				".#.#.\n" +
				".##.#\n",
			want: "5",
		},
		{
			name: "six squares",
			input: "#..#..#\n" +
				".......\n" +
				".......\n" +
				"#..#..#\n" +
				".......\n" +
				".......\n" +
				"#..#..#\n",
			want: "6",
		},
		{
			name: "six rotated pattern squares",
			input: "..#....\n" +
				"....#..\n" +
				".#....#\n" +
				"...#...\n" +
				"#....#.\n" +
				"..#....\n" +
				"....#..\n",
			want: "6",
		},
		{
			name: "fully filled seven",
			input: "#######\n" +
				"#######\n" +
				"#######\n" +
				"#######\n" +
				"#######\n" +
				"#######\n" +
				"#######\n",
			want: "196",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := solve(tt.input)
			if err != nil {
				t.Fatalf("solve() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("solve() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSolveRejectsMalformedInput(t *testing.T) {
	if _, err := solve("#.\n###"); err == nil {
		t.Fatal("solve() accepted a ragged grid")
	}
}
