package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

type Point struct {
	x, y int
}

func main() {
	file := flag.String("file", "test_01.txt", "File Name")
	flag.Parse()

	input := parseInput(*file)
	clean := cleanseInput(input)

	fmt.Println(clean)
	trees := getTreeCoordinates(clean)
	var squareCount int = 0

	for _, tree := range trees {
		fmt.Printf("Tree at coordinate (%v, %v)\n", tree.x, tree.y)
	}

	if isSquare(trees) {
		squareCount++
	}

	fmt.Printf("Square Count: %v\n", squareCount)
}

func parseInput(file string) string {
	file = fmt.Sprintf("tests/%v", file)
	raw, err := os.ReadFile(file)
	if err != nil {
		log.Fatalf("Failed tp open file at %s", file)
	}

	return string(raw)
}

func getTreeCoordinates(tmap []string) []Point {
	coordinates := make([]Point, 0)
	for x, line := range tmap {
		for y, item := range line {
			if isTree(string(item)) {
				point := Point{x, y}
				coordinates = append(coordinates, point)
			}
		}
	}

	return coordinates
}

func isTree(item string) bool {
	return item == "#"
}

func cleanseInput(input string) []string {
	input = strings.TrimSpace(input)
	clean := strings.Split(input, "\n")

	return clean
}

func isSquare(points []Point) bool {
	if len(points) > 4 {
		return false
	}

	return true
}

func sqDist(p1, p2 Point) int {
	x := p1.x - p2.x
	y := p1.y - p2.y

	return (x*x + y*y)
}
