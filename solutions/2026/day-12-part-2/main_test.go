package main

import (
	"strings"
	"testing"
)

func TestSolve(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name: "part two has no additional task",
			input: `Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##`,
			want: "0",
		},
		{
			name:    "empty input",
			input:   " \n\t",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := solve(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatal("solve() error = nil, want an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("solve() unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("solve() = %q, want %q", got, tt.want)
			}
			if strings.TrimSpace(got) != got {
				t.Fatalf("solve() = %q, answer contains surrounding whitespace", got)
			}
		})
	}
}
