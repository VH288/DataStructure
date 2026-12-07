package main

import "fmt"

type Node struct {
	Value int
	Next  *Node
}

func main() {
	head := &Node{Value: 10}
	head.Next = &Node{Value: 20}
	head.Next.Next = &Node{Value: 30}

	var values []int
	for node := head; node != nil; node = node.Next {
		values = append(values, node.Value)
	}
	fmt.Println(values)
}
