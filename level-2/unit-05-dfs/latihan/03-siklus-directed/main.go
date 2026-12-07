package main

import "fmt"

func main() {
	adj := [][]int{{1}, {2}, {0}}
	fmt.Println(HasDirectedCycle(adj))
}
