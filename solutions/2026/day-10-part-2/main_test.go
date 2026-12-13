package main

import (
	"strings"
	"testing"
)

func TestPartTwoExampleRegions(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name: "first region",
			input: `###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################`,
			expected: 21,
		},
		{
			name: "second region",
			input: `#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################`,
			expected: 16,
		},
		{
			name: "third region",
			input: `#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################`,
			expected: 34,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			regions, err := parseRegions(tt.input)
			if err != nil {
				t.Fatalf("parseRegions() error = %v", err)
			}
			got, err := minimumInstructions(regions[0])
			if err != nil {
				t.Fatalf("minimumInstructions() error = %v", err)
			}
			if got != tt.expected {
				t.Fatalf("minimumInstructions() = %d, want %d", got, tt.expected)
			}
		})
	}
}

func TestPartTwoExampleProduct(t *testing.T) {
	input := strings.Join([]string{
		`###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################`,
		`#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################`,
		`#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################`,
	}, "\n\n")

	got, err := solve(input)
	if err != nil {
		t.Fatalf("solve() error = %v", err)
	}
	if got != "11424" {
		t.Fatalf("solve() = %q, want %q", got, "11424")
	}
}

func TestScaleOneRow(t *testing.T) {
	input := "#" + strings.Repeat("@", 20) + strings.Repeat("S", 20) + "#"
	got, err := solve(input)
	if err != nil {
		t.Fatalf("solve() error = %v", err)
	}
	if got != "20" {
		t.Fatalf("solve() = %q, want %q", got, "20")
	}
}
