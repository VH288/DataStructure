package main

import "fmt"

func main() {
	head := &Node{Value: 1, Next: &Node{Value: 2, Next: &Node{Value: 3}}}
	head = Reverse(head)
	var values []int
	for node := head; node != nil; node = node.Next {
		values = append(values, node.Value)
	}
	fmt.Println(values)
}
