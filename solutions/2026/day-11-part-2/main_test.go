package main

import (
	"strings"
	"testing"
)

func TestSolve(t *testing.T) {
	example := `acc = acc + 48 if acc < 460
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
acc = acc + -359
`

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "part two example", input: example, want: "40"},
		{name: "no instructions", input: "", want: "1"},
		{name: "zero offset scale", input: strings.Repeat("acc = acc + 0\n", 1000), want: "1"},
		{name: "no matching locations", input: "acc = 2026 - acc if acc > 2025\n", want: "0"},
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
