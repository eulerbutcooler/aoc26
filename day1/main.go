package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type pair struct {
	val   int
	count int
}

type pairHeap struct {
	items []pair
	less  func(a, b pair) bool
}

func (h pairHeap) Len() int {
	return len(h.items)
}

func (h pairHeap) Less(i, j int) bool {
	return h.less(h.items[i], h.items[j])
}

func (h pairHeap) Swap(i, j int) {
	h.items[i], h.items[j] = h.items[j], h.items[i]
}

func (h *pairHeap) Push(x any) {
	h.items = append(h.items, x.(pair))
}

func (h *pairHeap) Pop() any {
	old := h.items
	n := len(old)
	item := old[n-1]
	h.items = old[:n-1]
	return item
}
func topN(counts map[int]int, n int, less func(a, b pair) bool) []pair {
	if n <= 0 {
		return nil
	}

	h := &pairHeap{less: less}
	heap.Init(h)

	for val, count := range counts {
		candidate := pair{val: val, count: count}

		if h.Len() < n {
			heap.Push(h, candidate)
			continue
		}

		if less(h.items[0], candidate) {
			h.items[0] = candidate
			heap.Fix(h, 0)
		}
	}

	result := make([]pair, h.Len())
	for i := len(result) - 1; i >= 0; i-- {
		result[i] = heap.Pop(h).(pair)
	}

	return result
}

func multiplyValues(items []pair) int64 {
	product := int64(1)
	for _, item := range items {
		product *= int64(item.val)
	}
	return product
}

func main() {
	counts := make(map[int]int)

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 10*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		value, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("invalid number %q: %v", line, err)
		}

		counts[value]++
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	// Min-heap by count: root is the smallest count.
	most := topN(counts, 3, func(a, b pair) bool {
		return a.count < b.count
	})

	// Max-heap by count: root is the largest count.
	least := topN(counts, 3, func(a, b pair) bool {
		return a.count > b.count
	})

	fmt.Println("3 most common:")
	for i, p := range most {
		fmt.Printf("%d. %d: %d times\n", i+1, p.val, p.count)
	}

	fmt.Println("3 least common:")
	for i, p := range least {
		fmt.Printf("%d. %d: %d times\n", i+1, p.val, p.count)
	}
	fmt.Printf("product of most common: %d\n", multiplyValues(most))
	fmt.Printf("product of least common: %d\n", multiplyValues(least))
}
