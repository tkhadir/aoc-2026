package main

import "testing"

func TestSolve(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name: "example",
			input: `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
`,
			want: "10185,13797",
		},
		{
			name: "direct coordinates",
			input: `SHOVEL is at 12,-4
`,
			want: "12,-4",
		},
		{
			name: "offset and midpoint",
			input: `A is at 4,10
B is +2,-6 from A
SHOVEL is between A and B
`,
			want: "5,7",
		},
		{
			name: "ambiguous offset from shovel",
			input: `A is +1,+2 from SHOVEL
`,
			wantErr: true,
		},
		{
			name: "ambiguous midpoint",
			input: `SHOVEL is between A and B
`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := solve(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("solve() = %q, want an error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("solve() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("solve() = %q, want %q", got, tt.want)
			}
		})
	}
}
