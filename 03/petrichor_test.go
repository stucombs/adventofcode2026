package main

import (
	"reflect"
	"testing"
)

func TestCleanseInput(t *testing.T) {
	a := " \ns\nt\nr\ni\nn\ng "
	clean_a := cleanseInput(a)
	expect_a := []string{"s", "t", "r", "i", "n", "g"}

	if !reflect.DeepEqual(clean_a, expect_a) {
		t.Fatalf("Got %v Expected %v", clean_a, expect_a)
	}

	b := " string\nstring "
	clean_b := cleanseInput(b)
	expect_b := []string{"string", "string"}

	if !reflect.DeepEqual(clean_b, expect_b) {
		t.Fatalf("Got %v Expected %v", clean_b, expect_b)
	}
}

func TestIsTree(t *testing.T) {
	input_a, input_b, input_c := "#", ".", "b"
	test_a, test_b, test_c := isTree(input_a), isTree(input_b), isTree(input_c)
	expect_a, expect_b, expect_c := true, false, false

	if test_a != expect_a {
		t.Fatalf("Got %v Expected %v", test_a, expect_a)
	}

	if test_b != expect_b {
		t.Fatalf("Got %v Expected %v", test_b, expect_b)
	}

	if test_c != expect_c {
		t.Fatalf("Got %v Expected %v", test_c, expect_c)
	}
}

func TestGetTreeCoordinates(t *testing.T) {
	input_a := `
#...#
.....
.....
.....
#...#`

	input_b := `
.#..#
.....
.....
.#..#
.....`

	input_c := `
.....
.....
.##..
.##..
.....`

	input_d := `
#.###
.##.#
##.##
.#.#.
.##.#`

	coor_a := []Point{{x: 0, y: 0}, {x: 0, y: 4}, {x: 4, y: 0}, {x: 4, y: 4}}
	coor_b := []Point{{x: 0, y: 1}, {x: 0, y: 4}, {x: 3, y: 1}, {x: 3, y: 4}}
	coor_c := []Point{{x: 2, y: 1}, {x: 2, y: 2}, {x: 3, y: 1}, {x: 3, y: 2}}
	coor_d := []Point{{x: 0, y: 0}, {x: 0, y: 2}, {x: 0, y: 3}, {x: 0, y: 4},
		{x: 1, y: 1}, {x: 1, y: 2}, {x: 1, y: 4},
		{x: 2, y: 0}, {x: 2, y: 1}, {x: 2, y: 3}, {x: 2, y: 4},
		{x: 3, y: 1}, {x: 3, y: 3},
		{x: 4, y: 1}, {x: 4, y: 2}, {x: 4, y: 4}}

	clean_a := cleanseInput(input_a)
	answer_a := getTreeCoordinates(clean_a)
	if !reflect.DeepEqual(coor_a, answer_a) {
		t.Fatalf("Invalid coordinates. Got %v, expected %v", answer_a, coor_a)
	}

	clean_b := cleanseInput(input_b)
	answer_b := getTreeCoordinates(clean_b)
	if !reflect.DeepEqual(coor_b, answer_b) {
		t.Fatalf("Invalid coordinates. Got %v, expected %v", answer_b, coor_b)
	}

	clean_c := cleanseInput(input_c)
	answer_c := getTreeCoordinates(clean_c)
	if !reflect.DeepEqual(coor_c, answer_c) {
		t.Fatalf("Invalid coordinates. Got %v, expected %v", answer_c, coor_c)
	}

	clean_d := cleanseInput(input_d)
	answer_d := getTreeCoordinates(clean_d)
	if !reflect.DeepEqual(coor_d, answer_d) {
		t.Fatalf("Invalid coordinates. Got %v, expected %v", answer_d, coor_d)
	}

}

func TestIsSquare(t *testing.T) {
	square_a := []Point{{x: 0, y: 1}, {x: 1, y: 1}, {x: 0, y: 0}, {x: 1, y: 0}}
	square_b := []Point{{x: 0, y: 1}, {x: 1, y: 1}, {x: 0, y: 0}, {x: 1, y: 0}, {x: 0, y: 2}}
	square_c := []Point{{x: 0, y: 2}, {x: 1, y: 1}, {x: 0, y: 0}, {x: 1, y: 0}}

	answer_a := isSquare(square_a)
	expect_a := true
	if answer_a != expect_a {
		t.Fatalf("Invalid square check. Got %v, expected %v", answer_a, expect_a)
	}

	answer_b := isSquare(square_b)
	expect_b := false
	if answer_b != expect_b {
		t.Fatalf("Invalid square check. Got %v, expected %v", answer_b, expect_b)
	}

	answer_c := isSquare(square_c)
	expect_c := false
	if answer_c != expect_c {
		t.Fatalf("Invalid square check. Got %v, expected %v", answer_c, expect_c)
	}
}
