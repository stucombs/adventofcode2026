package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

// go run dusty.go --file=test.txt
// go run dusty.go --file=test.txt --order=bottom
// go run dusty.go --file=puzzle.txt
// go run dusty.go --file=puzzle.txt --order=bottom

func main() {
	file := flag.String("file", "puzzle.txt", "File name")
	order := flag.String("order", "top", "Order values by")
	flag.Parse()

	top := *order == "top"

	input := parseInput(*file)
	idMap := getItemsCount(input)
	a, b, c := getValues(idMap, top)
	answer := multiplyInputs(a, b, c)

	fmt.Printf("ANSWER: %v\n", answer)
}

func parseInput(file string) []string {
	raw, err := os.ReadFile(file)
	if err != nil {
		log.Fatalf("Failed to open file at %s", file)
	}

	data := strings.Split(string(raw), "\n")
	return data
}

func getItemsCount(items []string) map[string]int {
	itemCount := make(map[string]int)
	for _, item := range items {
		_, ok := itemCount[item]
		if ok {
			itemCount[item]++
		} else {
			itemCount[item] = 1
		}
	}

	return itemCount
}

func getValues(idMap map[string]int, top bool) (int, int, int) {
	keys := make([]string, 0, len(idMap))

	for key := range idMap {
		keys = append(keys, key)
	}

	if top {
		sort.Slice(keys, func(i, j int) bool {
			return idMap[keys[i]] > idMap[keys[j]]
		})
	} else {
		sort.Slice(keys, func(i, j int) bool {
			return idMap[keys[i]] < idMap[keys[j]]
		})
	}

	a, err := strconv.Atoi(keys[0])
	if err != nil {
		log.Fatalf("An error occurred while converting to integer: %v", err)
	}
	b, err := strconv.Atoi(keys[1])
	if err != nil {
		log.Fatalf("An error occurred while converting to integer: %v", err)
	}
	c, err := strconv.Atoi(keys[2])
	if err != nil {
		log.Fatalf("An error occurred while converting to integer: %v", err)
	}

	return a, b, c
}

func multiplyInputs(a, b, c int) int {
	return a * b * c
}
