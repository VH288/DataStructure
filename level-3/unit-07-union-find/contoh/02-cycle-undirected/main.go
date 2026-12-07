package main

import "fmt"

func root(parent []int, x int) int {
	for parent[x] != x {
		x = parent[x]
	}
	return x
}

func main() {
	parent := []int{0, 1, 2}
	for _, edge := range [][2]int{{0, 1}, {1, 2}, {2, 0}} {
		a, b := root(parent, edge[0]), root(parent, edge[1])
		if a == b {
			fmt.Println("sisi penutup siklus:", edge)
			break
		}
		parent[b] = a
	}
}
