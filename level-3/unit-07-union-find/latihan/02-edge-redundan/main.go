package main

import "fmt"

func main() {
	edge, found := FirstRedundantEdge(3, [][2]int{{0, 1}, {1, 2}, {2, 0}})
	fmt.Println(edge, found)
}
