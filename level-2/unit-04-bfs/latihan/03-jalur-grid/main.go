package main

import "fmt"

func main() {
	fmt.Println(GridDistance([][]int{{0, 0, 1}, {1, 0, 0}}, [2]int{0, 0}, [2]int{1, 2}))
}
