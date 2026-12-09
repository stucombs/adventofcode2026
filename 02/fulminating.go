package main

import (
	"flag"
	"fmt"
)

// obbvb 16
// roygbv 11
// vbgyor 30
// vvvvvv 35

func main() {
	program := flag.String("program", "obbvb", "Program for robot")
	flag.Parse()

	total := solve(*program)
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
			fmt.Printf("Start %d\n", start)
			if (string(key) != string(colorKey[start])) {
				moves++
				start++
			} else {
				fmt.Printf("Key: %v | Color: %v | Exit Moves: %v\n", string(key), string(colorKey[start]), moves)
				total += moves
				active = false
			}
		}
	}

	return total
}
