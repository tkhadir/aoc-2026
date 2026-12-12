package main

import "testing"

func TestSolveExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "three least common IDs",
			input: "45 78 55",
			want:  "193050",
		},
		{
			name:  "frequency breaks tie",
			input: "10 10 20 30 30 30 40",
			want:  "8000",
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
