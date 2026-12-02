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
	top := *order == "top"
	flag.Parse()

	answer := solve(*file, top)
	fmt.Printf("ANSWER: %v\n", answer)
}

func solve(data string, top bool) int {
	input := parseInput(data)
	idMap := getItemsCount(input)
	a, b, c := getValues(idMap, top)

	return multiplyInputs(a, b, c)
}

func parseInput(file string) []string {
	raw, err := os.ReadFile(file)
	if err != nil {
		log.Fatalf("Failed to open file at %s", file)
	}

	data := strings.Split(string(raw), "\n")
	return data
}

func getItemsCount(items []string) map[int]int {
	counts := make(map[int]int)
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		id, err := strconv.Atoi(item)
		if err != nil {
			log.Fatalf("Bad ID %v: %v\n", item, err)
		}

		counts[id]++
	}

	return counts
}

func getValues(idMap map[int]int, top bool) (int, int, int) {
	keys := make([]int, 0, len(idMap))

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

	a, b, c := keys[0], keys[1], keys[2]
	return a, b, c
}

func multiplyInputs(a, b, c int) int {
	return a * b * c
}
