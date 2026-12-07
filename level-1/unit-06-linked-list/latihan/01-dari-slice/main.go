package main

import "fmt"

func main() {
	head := FromSlice([]int{1, 2, 3})
	var values []int
	for node := head; node != nil; node = node.Next {
		values = append(values, node.Value)
	}
	fmt.Println(values)
}
