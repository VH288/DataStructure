package main

import "fmt"

type Node struct {
	Value int
	Next  *Node
}

func main() {
	head := &Node{Value: 10, Next: &Node{Value: 20, Next: &Node{Value: 30}}}

	inserted := &Node{Value: 15, Next: head.Next}
	head.Next = inserted
	inserted.Next = inserted.Next.Next // Lewati node 20.

	var values []int
	for node := head; node != nil; node = node.Next {
		values = append(values, node.Value)
	}
	fmt.Println(values)
}
