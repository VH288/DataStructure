package main

import (
	"fmt"
	"slices"
)

// Penjelasan: ../../README.md#02--rekonstruksi-jalur · Peta belajar: ../../../../README.md

type edge struct{ to, weight int }

func main() {
	const source, target = 0, 3
	adj := [][]edge{
		{{1, 4}, {2, 1}},
		{{3, 1}},
		{{1, 2}, {3, 5}},
		nil,
	}
	dist := make([]int, len(adj))
	parent := make([]int, len(adj))
	settled := make([]bool, len(adj))
	for v := range dist {
		dist[v], parent[v] = -1, -1
	}
	dist[source] = 0

	for {
		u := -1
		for v, d := range dist {
			if !settled[v] && d != -1 && (u == -1 || d < dist[u]) {
				u = v
			}
		}
		if u == -1 {
			fmt.Println("tidak ada jalur")
			return
		}
		if u == target {
			break
		}
		settled[u] = true
		for _, e := range adj[u] {
			candidate := dist[u] + e.weight
			if dist[e.to] == -1 || candidate < dist[e.to] {
				dist[e.to], parent[e.to] = candidate, u
			}
		}
	}

	var path []int
	for v := target; v != -1; v = parent[v] {
		path = append(path, v)
	}
	slices.Reverse(path)
	fmt.Println("jalur:", path)
	fmt.Println("biaya:", dist[target])
}
