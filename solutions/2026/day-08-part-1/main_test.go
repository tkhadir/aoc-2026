package main

import "testing"

func TestSolveExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "statement example",
			input: `Seed: abcde
Password start: 60
Password length: 8
`,
			want: "dceacbed",
		},
		{
			name:  "compact three line input",
			input: "abcde\n60\n8\n",
			want:  "dceacbed",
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
