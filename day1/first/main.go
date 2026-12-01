package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type item struct {
	val   int
	count int
}

type minHeap []item

func (h minHeap) Len() int { return len(h) }
func (h minHeap) Less(i, j int) bool {
	if h[i].count != h[j].count {
		return h[i].count < h[j].count
	}
	return h[i].val > h[j].val
}
func (h minHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)   { *h = append(*h, x.(item)) }
func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func countIdsfromFile(path string) (map[int]int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	freq := make(map[int]int)
	scanner := bufio.NewScanner(file)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d (%q): %w", lineNum, line, err)
		}

		freq[num]++
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return freq, nil
}

func topKFromFreqHeap(freq map[int]int, k int) []item {
	if k <= 0 || len(freq) == 0 {
		return nil
	}

	h := &minHeap{}
	heap.Init(h)

	for val, count := range freq {
		heap.Push(h, item{val: val, count: count})
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	res := make([]item, h.Len())
	for i := len(res) - 1; i >= 0; i-- {
		res[i] = heap.Pop(h).(item)
	}
	return res
}

func main() {

	freq, err := countIdsfromFile("input.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	k := 3
	top := topKFromFreqHeap(freq, k)

	result := 1
	for rank, it := range top {
		fmt.Printf("%d, number=%d cont=%d\n", rank+1, it.val, it.count)
		result *= it.val
	}

	fmt.Printf("final result: %d\n", result)
}
