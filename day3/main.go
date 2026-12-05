package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func returnGridFromFile(path string) ([][]rune, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var grid [][]rune

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		grid = append(grid, []rune(line))
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return grid, nil
}

func countSquaresFromTopLeft(grid [][]rune, topRow, leftCol int) int {
	if len(grid) == 0 || topRow < 0 || topRow >= len(grid) {
		return 0
	}
	if leftCol < 0 || leftCol >= len(grid[topRow]) {
		return 0
	}

	count := 0
	for rightCol := leftCol + 1; rightCol < len(grid[topRow]); rightCol++ {
		if grid[topRow][rightCol] != '#' {
			continue
		}

		length := rightCol - leftCol
		if topRow+length >= len(grid) {
			continue
		}
		if grid[topRow+length][leftCol] != '#' || grid[topRow+length][rightCol] != '#' {
			continue
		}
		count++
	}

	return count
}

func countSquaresFromTopLeftAnyRotation(grid [][]rune, topRow, leftCol int) int {
	if len(grid) == 0 || topRow < 0 || topRow >= len(grid) {
		return 0
	}
	if leftCol < 0 || leftCol >= len(grid[topRow]) {
		return 0
	}

	count := 0
	for row := topRow; row < len(grid); row++ {
		for cellIdx, cell := range grid[row] {
			if cell != '#' {
				continue
			}

			p := row - topRow
			q := cellIdx - leftCol

			if q < 0 {
				continue
			}
			if leftCol-q < 0 || leftCol-q >= len(grid[topRow]) {
				continue
			}
			if cellIdx-q < 0 {
				continue
			}
			if topRow+p >= len(grid) {
				continue
			}
			if row+p >= len(grid) {
				continue
			}
			if grid[topRow+p][leftCol-q] != '#' {
				continue
			}
			if grid[row+p][cellIdx-q] != '#' {
				continue
			}

			count++
		}
	}

	return count
}

func main() {
	grid, err := returnGridFromFile("input.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: ", err)
		os.Exit(1)
	}

	answer := 0
	for rowIdx, row := range grid {
		for cellIdx, cell := range row {
			if cell == '.' {
				continue
			}
			answer += countSquaresFromTopLeft(grid, rowIdx, cellIdx)
		}
	}
	fmt.Println(answer)

	answer = 0
	for rowIdx, row := range grid {
		for cellIdx, cell := range row {
			if cell == '.' {
				continue
			}
			answer += countSquaresFromTopLeftAnyRotation(grid, rowIdx, cellIdx)
		}
	}
	fmt.Println(answer)

}
