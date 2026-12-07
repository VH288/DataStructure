package main

import "fmt"

func main() {
	adj := [][]int{{1, 2}, {3}, nil, nil}
	visited := make([]bool, len(adj))
	var order []int

	var visit func(int)
	visit = func(v int) {
		visited[v] = true
		order = append(order, v)
		for _, u := range adj[v] {
			if !visited[u] {
				visit(u)
			}
		}
	}

	visit(0)
	fmt.Println(order)
}
