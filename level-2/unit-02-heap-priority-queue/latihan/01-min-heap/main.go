package main

import "fmt"

func main() {
	var h MinHeap
	for _, value := range []int{5, 2, 8, 1} {
		h.Push(value)
	}

	var result [4]int
	for i := range result {
		result[i], _ = h.Pop()
	}
	fmt.Println(result)
}
