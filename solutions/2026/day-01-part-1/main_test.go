package main

import "testing"

func TestSolve(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "statement example",
			input: `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`,
			want: "186276",
		},
		{
			name:  "three distinct IDs",
			input: "2\n2\n3\n3\n3\n1",
			want:  "6",
		},
		{
			name:  "input with extra whitespace",
			input: " \n10\t10\n20\n30\n20\n ",
			want:  "6000",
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

func TestSolveErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty input", input: ""},
		{name: "malformed ID", input: "1\nnot-an-id\n2"},
		{name: "fewer than three distinct IDs", input: "1\n1\n2\n2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := solve(tt.input); err == nil {
				t.Fatalf("solve() = %q, want an error", got)
			}
		})
	}
}
