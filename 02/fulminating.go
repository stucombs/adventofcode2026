package main

import (
	"flag"
	"fmt"
)

func main() {
	program := flag.String("program", "obbvb", "Program for robot")
	flag.Parse()

	total := solve(*program)
	fmt.Printf("PROGRAM INPUT: %v\n", *program)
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
