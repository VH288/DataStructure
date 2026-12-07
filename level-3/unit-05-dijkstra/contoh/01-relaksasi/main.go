package main

import (
	"container/heap"
	"fmt"
)

// Penjelasan: ../../README.md#01--relaksasi · Peta belajar: ../../../../README.md

type edge struct{ to, weight int }
type entry struct{ vertex, distance int }
type minHeap []entry

func (h minHeap) Len() int      { return len(h) }
func (h minHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h minHeap) Less(i, j int) bool {
	if h[i].distance == h[j].distance {
		return h[i].vertex < h[j].vertex
	}
	return h[i].distance < h[j].distance
}

func (h *minHeap) Push(x any) { *h = append(*h, x.(entry)) }
func (h *minHeap) Pop() any {
	last := len(*h) - 1
	x := (*h)[last]
	*h = (*h)[:last]
	return x
}

func main() {
	const n, source = 4, 0
	edges := [][3]int{{0, 1, 4}, {0, 2, 1}, {2, 1, 2}, {1, 3, 1}, {2, 3, 5}}
	adj := make([][]edge, n)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], edge{to: e[1], weight: e[2]})
	}

	dist := make([]int, n)
	for v := range dist {
		dist[v] = -1
	}
	dist[source] = 0
	var queue minHeap
	heap.Push(&queue, entry{vertex: source, distance: 0})
	for queue.Len() > 0 {
		cur := heap.Pop(&queue).(entry)
		if cur.distance != dist[cur.vertex] {
			fmt.Printf("lewati %d: jarak lama %d, sekarang %d\n", cur.vertex, cur.distance, dist[cur.vertex])
			continue
		}
		for _, e := range adj[cur.vertex] {
			candidate := cur.distance + e.weight
			if dist[e.to] != -1 && candidate >= dist[e.to] {
				continue
			}
			fmt.Printf("%d -> %d: %d menjadi %d\n", cur.vertex, e.to, dist[e.to], candidate)
			dist[e.to] = candidate
			heap.Push(&queue, entry{vertex: e.to, distance: candidate})
		}
	}
	fmt.Println("jarak:", dist)
}
