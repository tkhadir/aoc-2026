package main

import "testing"

func TestSolvePartTwoExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "rearranged rybryb", input: "rybryb", want: "32"},
		{name: "rearranged vrvbvg", input: "vrvbvg", want: "33"},
		{name: "rearranged groovyyoyo", input: "groovyyoyo", want: "55"},
		{name: "rearranged long sequence", input: "roygbvroygbvroygbv", want: "103"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := solve(tt.input)
			if err != nil {
				t.Fatalf("solve(%q) returned error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("solve(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestSolvePartTwoEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "one red instruction", input: "r", want: "6"},
		{name: "surrounding whitespace", input: "  rybryb\n", want: "32"},
		{name: "empty input", input: "", wantErr: true},
		{name: "invalid instruction", input: "roygx", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := solve(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("solve(%q) returned %q, want an error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("solve(%q) returned error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("solve(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
