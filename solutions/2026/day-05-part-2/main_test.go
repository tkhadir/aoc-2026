package main

import "testing"

func TestSolve(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "part two example",
			input: "[9] [*9] [/2] [1->9] [oct] [bksp]",
			want:  "35332647",
		},
		{
			name:  "four digit safety limit",
			input: "[9999] [*2]",
			want:  "9999",
		},
		{
			name:  "backspace",
			input: "[1] [bksp]",
			want:  "1234",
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
