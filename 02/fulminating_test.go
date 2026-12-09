package main

import "testing"

func TestSolve(t *testing.T) {
	answer_a, answer_b, answer_c, answer_d := 16, 11, 30, 35

	solve_a := solve("obbvb")
	if solve_a != answer_a {
		t.Fatalf("Got %d, expected %d", solve_a, answer_a)
	}

	solve_b := solve("roygbv")
	if solve_b != answer_b {
		t.Fatalf("Got %d, expected %d", solve_b, answer_b)
	}

	solve_c := solve("vbgyor")
	if solve_c != answer_c {
		t.Fatalf("Got %d, expected %d", solve_c, answer_c)
	}

	solve_d := solve("vvvvvv")
	if solve_d != answer_d {
		t.Fatalf("Got %d, expected %d", solve_d, answer_d)
	}
}
