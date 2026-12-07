package main

import "fmt"

func root(parent []int, x int) int {
	for x != parent[x] {
		parent[x] = parent[parent[x]]
		x = parent[x]
	}
	return x
}

func main() {
	parent := []int{0, 1, 2, 3, 4}
	size := []int{1, 1, 1, 1, 1}
	components := len(parent)
	for _, edge := range [][2]int{{0, 1}, {1, 2}} {
		a, b := root(parent, edge[0]), root(parent, edge[1])
		if a == b {
			continue
		}
		if size[a] < size[b] {
			a, b = b, a
		}
		parent[b] = a
		size[a] += size[b]
		components--
	}
	fmt.Println("0 dan 2 terhubung:", root(parent, 0) == root(parent, 2))
	fmt.Println("0 dan 4 terhubung:", root(parent, 0) == root(parent, 4))
	fmt.Println("jumlah komponen:", components)
}
