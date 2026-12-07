package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func extractAlphabet(barcode string) []rune {
	seen := make(map[rune]bool)
	var b strings.Builder

	for _, ch := range barcode {
		if ch != '?' && !seen[ch] {
			seen[ch] = true
			b.WriteRune(ch)
		}
	}

	return []rune(b.String())
}

func validatePattern(pattern, barcodeRunes []rune) bool {
	if len(pattern) == 0 {
		return false
	}

	j := 0
	for _, ch := range barcodeRunes {
		if ch != '?' && pattern[j] != ch {
			return false
		}
		j++
		if j >= len(pattern) {
			j = 0
		}
	}
	return true
}

func validPatternsOfLength(alphabet []rune, barcodeRunes []rune, k int, yield func([]rune)) {
	if len(alphabet) == 0 || k <= 0 {
		return
	}

	current := make([]rune, k)

	conflictsAtPos := func(pos int, candidate rune) bool {
		for idx := pos; idx < len(barcodeRunes); idx += k {
			if barcodeRunes[idx] != '?' && barcodeRunes[idx] != candidate {
				return true
			}
		}
		return false
	}

	var dfs func(pos int)
	dfs = func(pos int) {
		if pos == k {
			out := make([]rune, k)
			copy(out, current)
			yield(out)
			return
		}
		for _, ch := range alphabet {
			if conflictsAtPos(pos, ch) {
				continue
			}
			current[pos] = ch
			dfs(pos + 1)
		}
	}

	dfs(0)
}

func calculateShortestInstruction(barcode string) int {
	barcodeRunes := []rune(barcode)
	alphabet := extractAlphabet(barcode)
	if len(alphabet) == 0 {
		return 1
	}

	for length := 1; length <= len(barcodeRunes); length++ {
		found := false
		validPatternsOfLength(alphabet, barcodeRunes, length, func(r []rune) {
			if validatePattern(r, barcodeRunes) {
				found = true
			}
		})
		if found {
			return length
		}
	}

	return 0
}

func readBarcodesFromPath(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var barcodes []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		barcodes = append(barcodes, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return barcodes, nil
}

func findShortestPattern(barcode string, fallbackRune rune) (string, bool) {
	runes := []rune(barcode)
	n := len(runes)
	if n == 0 {
		return "", false
	}

	for k := 1; k <= n; k++ {
		pattern := make([]rune, k)
		hasConstraint := make([]bool, k)
		conflict := false

		for i, ch := range runes {
			if ch == '?' {
				continue
			}
			pos := i % k
			if !hasConstraint[pos] {
				pattern[pos] = ch
				hasConstraint[pos] = true
			} else if pattern[pos] != ch {
				conflict = true
				break
			}
		}

		if conflict {
			continue
		}

		for pos := 0; pos < k; pos++ {
			if !hasConstraint[pos] {
				pattern[pos] = fallbackRune
			}
		}

		return string(pattern), true
	}

	return "", false
}

func main() {
	barcodes, err := readBarcodesFromPath("input.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error reading input: %w", err)
		os.Exit(1)
	}

	answer := 0
	var b strings.Builder
	for _, barcode := range barcodes {
		b.WriteString(barcode)
		numberOfInstructions := calculateShortestInstruction(barcode)
		answer += numberOfInstructions
	}

	fmt.Printf("Final number of instructions: %d", answer)

	finalBarcode := b.String()
	numberOfInstructions, _ := findShortestPattern(finalBarcode, 'o')
	fmt.Printf("Nmber of instructions for one barcode: %d\n", len(numberOfInstructions))
}
