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
			name:    "empty input",
			input:   "",
			wantErr: true,
		},
		{
			name:    "fewer than three distinct IDs",
			input:   "1\n1\n2\n",
			wantErr: true,
		},
		{
			name:  "blank lines and deterministic tie",
			input: "\n3\n\n2\n1\n",
			want:  "6",
		},
		{
			name:    "malformed ID",
			input:   "1\nnot-an-id\n2\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := solve(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("solve() error = nil, want an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("solve() unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("solve() = %q, want %q", got, tt.want)
			}
		})
	}
}
