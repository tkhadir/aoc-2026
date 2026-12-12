package main

import "testing"

func TestSolveExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "one square",
			input: "#...#\n" +
				".....\n" +
				".....\n" +
				".....\n" +
				"#...#",
			want: "1",
		},
		{
			name: "single square shifted",
			input: ".#..#\n" +
				".....\n" +
				".....\n" +
				".#..#\n" +
				".....",
			want: "1",
		},
		{
			name: "two by two block",
			input: ".....\n" +
				".....\n" +
				".##..\n" +
				".##..\n" +
				".....",
			want: "1",
		},
		{
			name: "single square in irregular map",
			input: "#.###\n" +
				".##.#\n" +
				"##.##\n" +
				".#.#.\n" +
				".##.#",
			want: "1",
		},
		{
			name: "two squares",
			input: "#..#\n" +
				".##.\n" +
				".##.\n" +
				"#..#",
			want: "2",
		},
		{
			name: "two squares asymmetric",
			input: "#...#\n" +
				".....\n" +
				"..#.#\n" +
				".....\n" +
				"#.#.#",
			want: "2",
		},
		{
			name: "two large squares",
			input: "#...#..\n" +
				".......\n" +
				"..#...#\n" +
				".......\n" +
				"#...#..\n" +
				".......\n" +
				"..#...#",
			want: "2",
		},
		{
			name: "two squares staggered",
			input: ".##..\n" +
				".##.#\n" +
				".....\n" +
				"#.##.\n" +
				"..##.",
			want: "2",
		},
		{
			name: "five squares",
			input: "#.#.#\n" +
				".....\n" +
				"#.#.#\n" +
				".....\n" +
				"#.#.#",
			want: "5",
		},
		{
			name: "full grid",
			input: "#####\n" +
				"#####\n" +
				"#####\n" +
				"#####\n" +
				"#####",
			want: "30",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := solve(tt.input)
			if err != nil {
				t.Fatalf("solve() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("solve() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSolveRepeatedAndEmpty(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single tree", input: "#", want: "0"},
		{name: "all ground", input: ".#. \n", want: ""},
		{name: "minimum square", input: "##\n##", want: "1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := solve(tt.input)
			if tt.want == "" {
				if err == nil {
					t.Fatal("solve() expected an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("solve() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("solve() = %q, want %q", got, tt.want)
			}
		})
	}
}
