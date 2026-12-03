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

type comparatorHeap[T any] struct {
	data []T
	less func(a, b T) bool
}

func (h comparatorHeap[T]) Len() int           { return len(h.data) }
func (h comparatorHeap[T]) Less(i, j int) bool { return h.less(h.data[i], h.data[j]) }
func (h comparatorHeap[T]) Swap(i, j int)      { h.data[i], h.data[j] = h.data[j], h.data[i] }
func (h *comparatorHeap[T]) Push(x any)        { h.data = append(h.data, x.(T)) }
func (h *comparatorHeap[T]) Pop() any {
	old := h.data
	n := len(old)
	x := old[n-1]
	h.data = old[:n-1]
	return x
}

func selectKFromFreq(freq map[int]int, k int, worse func(a, b item) bool) []item {
	if k <= 0 || len(freq) == 0 {
		return nil
	}

	h := &comparatorHeap[item]{less: worse}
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

func main() {

	freq, err := countIdsfromFile("input.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	k := 3
	top := selectKFromFreq(freq, k, func(a, b item) bool {
		if a.count != b.count {
			return a.count < b.count
		}
		return a.val > b.val
	})

	result := 1
	for rank, it := range top {
		fmt.Printf("%d, number=%d cont=%d\n", rank+1, it.val, it.count)
		result *= it.val
	}

	fmt.Printf("first result: %d\n", result)

	least := selectKFromFreq(freq, k, func(a, b item) bool {
		if a.count != b.count {
			return a.count > b.count
		}
		return a.val < b.val
	})
	result = 1
	for rank, it := range least {
		fmt.Printf("%d, number=%d cont=%d\n", rank+1, it.val, it.count)
		result *= it.val
	}

	fmt.Printf("final result: %d\n", result)
}
