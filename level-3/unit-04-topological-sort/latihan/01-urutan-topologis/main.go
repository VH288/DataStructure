package main

import "fmt"

func main() {
	edges := [][2]int{{0, 2}, {1, 2}, {2, 3}}
	fmt.Println(TopologicalOrder(4, edges))
}
