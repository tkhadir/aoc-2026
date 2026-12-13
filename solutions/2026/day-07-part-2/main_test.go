package main

import "testing"

func TestSolvePartTwoExample(t *testing.T) {
	input := "A is at 10,20\nB is +2,-4 from A\nX is between A and B\n"
	answer, err := solve(input)
	if err != nil {
		t.Fatalf("solve returned error: %v", err)
	}
	if answer != "11,18" {
		t.Fatalf("solve answer = %q, want %q", answer, "11,18")
	}
}

func TestSolveStatementShovelExample(t *testing.T) {
	input := `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
`
	answer, err := solveForTarget(input, "SHOVEL")
	if err != nil {
		t.Fatalf("solveForTarget returned error: %v", err)
	}
	if answer != "10185,13797" {
		t.Fatalf("solveForTarget answer = %q, want %q", answer, "10185,13797")
	}
}

func TestSolveRejectsUnknownTarget(t *testing.T) {
	_, err := solve("A is at 1,2\n")
	if err == nil {
		t.Fatal("solve unexpectedly accepted input with no X location")
	}
}
