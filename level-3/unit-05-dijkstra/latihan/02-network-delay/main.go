package main

import "fmt"

func main() {
	edges := [][3]int{{0, 1, 1}, {1, 2, 2}}
	fmt.Println(NetworkDelay(3, edges, 0))
}
