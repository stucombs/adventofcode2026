package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

var INPUT_FILE = "./puzzle.txt"

func main() {
	input := parseInput(INPUT_FILE)
	idList := getItemsCount(input)
	a, b, c := getTopValues(idList)
	answer := multiplyInputs(a, b, c)

	fmt.Printf("ANSWER: %v\n", answer) // 186276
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
		val, ex := itemCount[item]
		if ex {
			itemCount[item] = val + 1
		} else {
			itemCount[item] = 1
		}
	}

	return itemCount
}

func getTopValues(idList map[string]int) (int, int, int) {
	keys := make([]string, 0, len(idList))

	for key := range idList {
		keys = append(keys, key)
	}

    sort.Slice(keys, func(i, j int) bool {
        return idList[keys[i]] < idList[keys[j]]
    })

	a, _ := strconv.Atoi(keys[0])
	b, _ := strconv.Atoi(keys[1])
	c, _ := strconv.Atoi(keys[2])

	return a, b, c
}

func multiplyInputs(a, b, c int) int {
	return a * b * c
}
