package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestExamplePartTwo(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "small",
			input: "...#..\n" +
				"......\n" +
				"F...F.\n" +
				"L..7..\n" +
				"......\n" +
				"...#..",
			want: "662985",
		},
		{
			name: "large",
			input: "..........\n" +
				".|.F..|...\n" +
				"..|....-..\n" +
				"...L.F-..J\n" +
				"L...#...-.\n" +
				".....-...|\n" +
				"..7#L..|..\n" +
				"|.........\n" +
				"..||..-.-.\n" +
				"..........",
			want: "2663193",
		},
		{
			name:  "four tile loop",
			input: "..\n..",
			want:  "20060",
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
	tests := []string{
		"",
		"...\n..",
		"...X...",
	}
	for _, input := range tests {
		if got, err := solve(input); err == nil {
			t.Fatalf("solve(%q) = %q, want an error", input, got)
		}
	}
}

func TestSolveScale(t *testing.T) {
	const width = 256
	input := "F" + strings.Repeat(".", width-2) + "7\n" +
		"L" + strings.Repeat(".", width-2) + "J"

	var total int64
	for c := 0; c < width; c++ {
		topCost, bottomCost := int64(3), int64(3)
		switch c {
		case 0:
			topCost, bottomCost = 5, 11
		case width - 1:
			topCost, bottomCost = 7, 13
		}
		total += topCost * int64(1+1000*c)
		total += bottomCost * int64(2+1000*c)
	}

	got, err := solve(input)
	if err != nil {
		t.Fatalf("solve() error = %v", err)
	}
	if got != fmt.Sprint(total) {
		t.Fatalf("solve() = %q, want %d", got, total)
	}
}
