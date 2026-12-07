package main

import "fmt"

func main() {
	adj := [][]int{{1, 2}, {3}, nil, nil}
	fmt.Println(DFSOrder(adj, 0))
}
