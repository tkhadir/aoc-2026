package main

import "testing"

func TestExampleGridOrientation(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

	tests := []struct {
		name   string
		target int
		want   string
	}{
		{name: "light1", target: 1, want: "11,20"},
		{name: "light2", target: 2, want: "10,22"},
		{name: "light3", target: 3, want: "12,20"},
		{name: "light7", target: 7, want: "12,22"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := solveTarget(input, test.target)
			if err != nil {
				t.Fatalf("solveTarget() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("solveTarget() = %q, want %q", got, test.want)
			}
		})
	}
}
