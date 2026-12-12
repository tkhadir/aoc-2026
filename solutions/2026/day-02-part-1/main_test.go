package main

import "testing"

func TestSolveExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "example obbvb", input: "obbvb", want: "16"},
		{name: "example roygbv", input: "roygbv", want: "11"},
		{name: "example vbgyor", input: "vbgyor", want: "30"},
		{name: "example vvvvvv", input: "vvvvvv", want: "35"},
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

func TestSolveEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "empty program", input: "", want: "0"},
		{name: "trailing newline", input: "o\n", want: "1"},
		{name: "invalid instruction", input: "ox", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := solve(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("solve(%q) returned no error", tt.input)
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
