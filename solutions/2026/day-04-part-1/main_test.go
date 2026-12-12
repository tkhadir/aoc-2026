package main

import "testing"

func TestSolveExample(t *testing.T) {
	input := "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???\n"

	got, err := solve(input)
	if err != nil {
		t.Fatalf("solve() error = %v", err)
	}
	if got != "16" {
		t.Fatalf("solve() = %q, want %q", got, "16")
	}
}

func TestSolveEdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single color", input: "b", want: "1"},
		{name: "known repeating prefix", input: "rgbrgbrgb", want: "3"},
		{name: "unknowns permit shorter period", input: "r?r?r", want: "1"},
		{name: "known colors conflict across unknowns", input: "r?o", want: "3"},
		{name: "all unknown", input: "????????", want: "1"},
		{name: "mixed barcodes", input: "r o?? ygyg", want: "4"},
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
