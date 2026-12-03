package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	input, err := readInput("input.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}
	distance := 0
	waypoint := 'r'
	for _, destination := range input {
		fmt.Println(string(destination))
		distance += calculateDistance(waypoint, destination)
		fmt.Printf("distance: %d\n", distance)
		waypoint = destination
	}
}

func readInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("Error reading the file: %s", path)
	}

	return strings.TrimSpace(string(data)), nil
}

func calculateDistance(waypoint, destination rune) int {
	var pattern []rune = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	var patternMap map[rune]int = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

	waypointStart := patternMap[waypoint]
	distance := 1

	i := waypointStart + 1
	if i >= 6 {
		i = 0
	}
	for destination != pattern[i] {
		distance++
		i++
		if i >= 6 {
			i = 0
		}
	}

	fmt.Printf("Calculated distance: %d\n", distance)
	return distance
}
