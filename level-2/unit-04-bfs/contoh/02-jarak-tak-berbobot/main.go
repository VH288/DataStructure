package main

import "fmt"

func main() {
	adj := [][]int{{1, 2}, {0, 3}, {0}, {1}}
	distance := make([]int, len(adj))
	for vertex := range distance {
		distance[vertex] = -1
	}
	distance[0] = 0
	queue := []int{0}

	for head := 0; head < len(queue); head++ {
		vertex := queue[head]
		for _, next := range adj[vertex] {
			if distance[next] == -1 {
				distance[next] = distance[vertex] + 1
				queue = append(queue, next)
			}
		}
	}
	fmt.Println(distance)
}
