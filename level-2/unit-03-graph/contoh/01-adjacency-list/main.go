package main

import "fmt"

func main() {
	// Edge (0,1) dan (1,2) muncul dari kedua arah; vertex 3 terisolasi.
	adj := [][]int{{1}, {0, 2}, {1}, {}}
	for vertex, neighbors := range adj {
		fmt.Printf("%d: %v\n", vertex, neighbors)
	}
}
