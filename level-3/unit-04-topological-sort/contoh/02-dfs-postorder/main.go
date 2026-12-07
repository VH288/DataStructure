package main

import (
	"fmt"
	"slices"
)

func postorder(adj [][]int) ([]int, bool) {
	const (
		baru = iota
		aktif
		selesai
	)
	status := make([]int, len(adj))
	order := make([]int, 0, len(adj))
	var visit func(int) bool
	visit = func(vertex int) bool {
		switch status[vertex] {
		case aktif:
			return false
		case selesai:
			return true
		}

		status[vertex] = aktif
		for _, next := range adj[vertex] {
			if !visit(next) {
				return false
			}
		}
		status[vertex] = selesai
		order = append(order, vertex)
		return true
	}

	for vertex := range adj {
		if status[vertex] == baru && !visit(vertex) {
			return nil, false
		}
	}
	return order, true
}

func tampilkan(n int, edges [][2]int) {
	adj := make([][]int, n)
	for _, edge := range edges {
		adj[edge[0]] = append(adj[edge[0]], edge[1])
	}
	order, ok := postorder(adj)
	if !ok {
		fmt.Println("siklus: true")
		return
	}
	slices.Reverse(order)
	fmt.Println("urutan DFS:", order)
}

func main() {
	tampilkan(4, [][2]int{{0, 2}, {1, 2}, {2, 3}})
	tampilkan(2, [][2]int{{0, 1}, {1, 0}})
}
