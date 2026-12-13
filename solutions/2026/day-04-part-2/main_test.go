package main

import "testing"

func TestSolve(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "part two example",
			input: `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`,
			want: "16",
		},
		{
			name:  "fully illegible",
			input: "???",
			want:  "1",
		},
		{
			name:  "one instruction",
			input: "??b?????",
			want:  "1",
		},
		{
			name:  "known sequence",
			input: "rgbrgbrgbr",
			want:  "3",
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
