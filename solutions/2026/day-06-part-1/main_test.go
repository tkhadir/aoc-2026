package main

import "testing"

func TestSolveExample(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

	got, err := solve(input)
	if err != nil {
		t.Fatalf("solve returned an error: %v", err)
	}
	if got != "6" {
		t.Fatalf("solve() = %q, want %q", got, "6")
	}
}

func TestSolveTable(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:    "single light",
			input:   "42-",
			want:    "42",
			wantErr: false,
		},
		{
			name: "five by five grid",
			input: `1-2,6
2-1,3,7
3-2,4,8
4-3,5,9
5-4,10
6-1,7,11
7-2,6,8,12
8-3,7,9,13
9-4,8,10,14
10-5,9,15
11-6,12,16
12-7,11,13,17
13-8,12,14,18
14-9,13,15,19
15-10,14,20
16-11,17,21
17-12,16,18,22
18-13,17,19,23
19-14,18,20,24
20-15,19,25
21-16,22
22-17,21,23
23-18,22,24
24-19,23,25
25-20,24`,
			want: "13",
		},
		{
			name:    "disconnected",
			input:   "1-2\n3-4",
			wantErr: true,
		},
		{
			name:    "malformed",
			input:   "1-nope",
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
				t.Fatalf("solve returned an error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("solve() = %q, want %q", got, tt.want)
			}
		})
	}
}
