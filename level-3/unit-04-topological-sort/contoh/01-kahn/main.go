package main

import (
	"container/heap"
	"fmt"
)

// readyHeap menyimpan vertex siap dengan indeks terkecil di puncak.
type readyHeap []int

func (h readyHeap) Len() int           { return len(h) }
func (h readyHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h readyHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *readyHeap) Push(value any) {
	*h = append(*h, value.(int))
}

func (h *readyHeap) Pop() any {
	last := len(*h) - 1
	value := (*h)[last]
	*h = (*h)[:last]
	return value
}

func main() {
	const n = 4
	edges := [][2]int{{0, 2}, {1, 2}, {2, 3}}
	adj := make([][]int, n)
	indegree := make([]int, n)
	for _, edge := range edges {
		from, to := edge[0], edge[1]
		adj[from] = append(adj[from], to)
		indegree[to]++
	}

	var ready readyHeap
	for vertex, degree := range indegree {
		if degree == 0 {
			ready = append(ready, vertex)
		}
	}
	heap.Init(&ready)
	order := make([]int, 0, n)
	for ready.Len() > 0 {
		vertex := heap.Pop(&ready).(int)
		order = append(order, vertex)
		for _, next := range adj[vertex] {
			indegree[next]--
			if indegree[next] == 0 {
				heap.Push(&ready, next)
			}
		}
	}
	fmt.Println(order)
}
