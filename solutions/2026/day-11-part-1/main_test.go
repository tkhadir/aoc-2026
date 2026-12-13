package main

import (
	"strings"
	"testing"
)

func TestSolveExample(t *testing.T) {
	input := `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`

	got, err := solve(input)
	if err != nil {
		t.Fatalf("solve returned error: %v", err)
	}
	if got != "3545" {
		t.Fatalf("solve() = %q, want %q", got, "3545")
	}
}

func TestSolveTable(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "no conditional",
			input: "acc = acc + 10\nacc = 100 - acc",
			want:  "-1936",
		},
		{
			name:  "less than applies",
			input: "acc = acc + 10 if acc < 2036",
			want:  "2036",
		},
		{
			name:  "greater than does not apply",
			input: "acc = acc + 10 if acc > 2026",
			want:  "2026",
		},
		{
			name:  "blank lines",
			input: "\nacc = acc + 1\n\n",
			want:  "2027",
		},
		{
			name:  "nontrivial scale",
			input: strings.TrimSpace(strings.Repeat("acc = acc + 1\n", 10000)),
			want:  "12026",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := solve(tt.input)
			if err != nil {
				t.Fatalf("solve returned error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("solve() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSolveRejectsMalformedInput(t *testing.T) {
	if _, err := solve("acc = acc * 1"); err == nil {
		t.Fatal("solve() accepted malformed input")
	}
	if _, err := solve(""); err == nil {
		t.Fatal("solve() accepted empty input")
	}
}
