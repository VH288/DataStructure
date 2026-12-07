package main

import "fmt"

func main() {
	adj := [][]int{{1, 2}, {0, 3}, {0}, {1}}
	visited := make([]bool, len(adj))
	queue := []int{0}
	visited[0] = true

	for head := 0; head < len(queue); head++ {
		for _, next := range adj[queue[head]] {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	fmt.Println(queue)
}
