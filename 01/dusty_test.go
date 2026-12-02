package main

import "testing"

func TestSolve(t *testing.T) {
	answer_a, answer_b := 186276, 225441216
	answer_c, answer_d := 193050, 62025920

	solve_a := solve("test.txt", true)
	if solve_a != answer_a {
		t.Fatalf("Got %d, expected %d", solve_a, answer_a)
	}

	solve_b := solve("puzzle.txt", true)
	if solve_b != answer_b {
		t.Fatalf("Got %d, expected %d", solve_b, answer_b)
	}

	solve_c := solve("test.txt", false)
	if solve_c != answer_c {
		t.Fatalf("Got %d, expected %d", solve_c, answer_c)
	}

	solve_d := solve("puzzle.txt", false)
	if solve_d != answer_d {
		t.Fatalf("Got %d, expected %d", solve_d, answer_d)
	}
}
