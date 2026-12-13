package main

import (
	"strings"
	"testing"
)

func TestSolveExample(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "part two example",
			input: "Seed: abcde\n" +
				"Password start: 60\n" +
				"Password length: 8\n",
			want: "edebcaac",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := solve(test.input)
			if err != nil {
				t.Fatalf("solve() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("solve() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestSolveRejectsMissingFields(t *testing.T) {
	input := "Seed: abcde\nPassword start: 60\n"
	_, err := solve(input)
	if err == nil {
		t.Fatal("solve() expected an error")
	}
	if !strings.Contains(err.Error(), "missing Password length") {
		t.Fatalf("solve() error = %q, want missing Password length", err)
	}
}

func TestExtendedLengthAtStepZero(t *testing.T) {
	got, ok := extendedLength(5, 0)
	if !ok {
		t.Fatal("extendedLength(5, 0) reported an error")
	}
	if got != 5 {
		t.Fatalf("extendedLength(5, 0) = %d, want 5", got)
	}
}
