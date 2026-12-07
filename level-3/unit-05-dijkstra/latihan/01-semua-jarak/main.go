package main

import "fmt"

func main() {
	edges := [][3]int{{0, 1, 4}, {0, 2, 1}, {2, 1, 2}, {1, 3, 1}, {2, 3, 5}}
	fmt.Println(ShortestDistances(4, edges, 0))
}
