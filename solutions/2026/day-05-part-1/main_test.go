package main

import "testing"

func TestSolveExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "fancy microwave",
			input: "[9] [*9] [/2] [1->9] [oct] [bksp]",
			want:  "4268",
		},
		{
			name:  "backspace and replacement through three presses",
			input: "[0] [0->8] [bksp]",
			want:  "976",
		},
		{
			name:  "octal conversion through three presses",
			input: "[123] [oct]",
			want:  "123780283",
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
