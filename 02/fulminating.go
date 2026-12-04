package main

import (
	"flag"
	"fmt"
)

func main() {
	program := flag.String("program", "obbvb", "Program for robot")
	flag.Parse()

	total := solve(*program)

	fmt.Printf("TOTAL: %d\n", total)
}

func solve(program string) int {
	colorKey := "roygbv"
	var total int
	var start = 0

	for _, key := range program {
		var moves int = 0
		for idx, color := range colorKey[start:] {
			// fmt.Printf("START: %v\n", start)
			if string(key) != string(color) {
				moves++
				fmt.Printf("Key: %v | Color: %v | Moves: %v\n", string(key), string(color), moves)
			} else {
				total += moves
				fmt.Printf("Key: %v | Color: %v | Total: %v\n", string(key), string(color), total)
				start = idx
				break
			}
		}
		fmt.Println("-----")
	}

	return total
}

// func getMoves() int {

// }
