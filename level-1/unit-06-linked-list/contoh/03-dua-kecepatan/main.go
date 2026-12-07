package main

import "fmt"

type Node struct {
	Value int
	Next  *Node
}

func main() {
	second := &Node{Value: 2}
	head := &Node{Value: 1, Next: second}
	second.Next = &Node{Value: 3, Next: &Node{Value: 4, Next: second}}

	// Fixture ini bersiklus, jadi fast tetap bukan nil setelah melangkah.
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		fmt.Println(slow.Value, fast.Value)
		if slow == fast {
			break
		}
	}
}
