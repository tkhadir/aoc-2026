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
			name:  "all IDs occur once",
			input: "10 20 30",
			want:  "6000",
		},
		{
			name:  "blank lines and repeated frequencies",
			input: "\n4\n4\n3\n3\n2\n2\n",
			want:  "24",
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

func TestSolveErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty input", input: ""},
		{name: "fewer than three distinct IDs", input: "1 1 2"},
		{name: "malformed ID", input: "1 abc 2"},
		{name: "negative ID", input: "1 -2 3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := solve(tt.input); err == nil {
				t.Fatal("solve() error = nil, want an error")
			}
		})
	}
}
