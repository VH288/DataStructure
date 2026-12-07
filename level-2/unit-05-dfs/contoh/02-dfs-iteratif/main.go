package main

import "fmt"

type frame struct {
	vertex int
	next   int
}

func main() {
	adj := [][]int{{1, 2}, {3}, nil, nil}
	visited := make([]bool, len(adj))
	var order []int
	var stack []frame

	enter := func(v int) {
		visited[v] = true
		order = append(order, v)
		stack = append(stack, frame{vertex: v})
	}

	enter(0)
	for len(stack) > 0 {
		top := len(stack) - 1
		neighbors := adj[stack[top].vertex]
		next := stack[top].next
		if next == len(neighbors) {
			stack = stack[:top]
			continue
		}

		u := neighbors[next]
		stack[top].next++
		if !visited[u] {
			enter(u)
		}
	}

	fmt.Println(order)
}
