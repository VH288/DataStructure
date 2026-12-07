package main

import "fmt"

func main() {
	angka := [3]int{10, 20, 30}
	bagian := angka[:2]
	bagian[0] = 99

	fmt.Println("array:", angka)
	fmt.Println("len slice:", len(bagian))
	fmt.Println("cap slice:", cap(bagian))
}
