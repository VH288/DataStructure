package main

import "fmt"

func main() {
	matrix := [][]int{{1, 2}, {3, 4}}
	queries := [][4]int{{0, 0, 1, 1}, {1, 0, 1, 1}}
	fmt.Println(SubmatrixSums(matrix, queries))
}
