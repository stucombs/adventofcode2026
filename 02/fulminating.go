package main

import (
	"flag"
	"fmt"
	"sort"
	"strings"
)

func main() {
	program := flag.String("program", "obbvb", "Program for robot")
	flag.Parse()

	maxProgram := getMaxProgram(*program)

	total := solve(maxProgram)
	fmt.Printf("PROGRAM INPUT: %v\n", maxProgram)
	fmt.Printf("TOTAL: %d\n", total)
}

func solve(program string) int {
	var colorKey string = "roygbv"
	var total int
	var start int = 0

	for _, key := range program {
		var moves int = 0
		active := true
		for active {
			if start == len(colorKey) {
				start = 0
			}
			if (string(key) != string(colorKey[start])) {
				moves++
				start++
			} else if (string(key) == string(colorKey[start]) && moves < 1) {
				// always move to the next instance of a letter if we start on a matching letter
				moves++
				start++
			} else {
				total += moves
				active = false
			}
		}
	}

	return total
}

func getMaxProgram(program string) string {
	maxProgram := make([]string, 0, len(program))
	for _, key := range program {
		maxProgram = append(maxProgram, string(key))
	}

	// implement custom sorting on slice
	maxProgram = sorter(maxProgram)

	return strings.Join(maxProgram, "")
}

func sorter(program []string) []string {
	colorKey := map[string]int {
		"r": 1,
		"v": 2,
		"b": 3,
		"g": 4,
		"y": 5,
		"o": 6,
	}

	sort.Slice(program, func(i, j int) bool {
		return colorKey[program[i]] < colorKey[program[j]]
	})

	return program
}
