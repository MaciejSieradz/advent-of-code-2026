package main

import (
	"fmt"
	"os"
	"strings"
)

var (
	pattern    []rune       = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	patternMap map[rune]int = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
)

func main() {
	input, err := readInput("input.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}

	part1Dist := walkDistance([]rune(input), 'r')
	fmt.Printf("Part 1 total distance: %d\n", part1Dist)

	// PART 2

	sortedInput := maximizeStepDistance([]rune(input), 'r')
	part2Dist := walkDistance(sortedInput, 'r')
	fmt.Printf("Part 2 reordered: %s\n", string(sortedInput))
	fmt.Printf("Part 2 total distance: %d\n", part2Dist)
}

func readInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}

	return strings.TrimSpace(string(data)), nil
}

func walkDistance(destinations []rune, start rune) int {
	total := 0
	waypoint := start
	for _, dest := range destinations {
		total += calculateDistance(waypoint, dest)
		waypoint = dest
	}
	return total
}

func calculateDistance(waypoint, destination rune) int {
	startIdx, okStart := patternMap[waypoint]
	if _, okDest := patternMap[destination]; !okStart || !okDest {
		return 0
	}

	distance := 1
	i := (startIdx + 1) % len(pattern)
	for pattern[i] != destination {
		distance++
		i = (i + 1) % len(pattern)
	}

	return distance
}

func maximizeStepDistance(runes []rune, start rune) []rune {
	remaining := append([]rune(nil), runes...)
	result := make([]rune, 0, len(remaining))
	waypoint := start

	for len(remaining) > 0 {
		bestIdx := 0
		bestDist := -1

		for i, cand := range remaining {
			d := calculateDistance(waypoint, cand)
			if d > bestDist {
				bestDist = d
				bestIdx = i
			}
		}

		chosen := remaining[bestIdx]
		result = append(result, chosen)
		waypoint = chosen

		remaining = append(remaining[:bestIdx], remaining[bestIdx+1:]...)
	}

	return result
}
