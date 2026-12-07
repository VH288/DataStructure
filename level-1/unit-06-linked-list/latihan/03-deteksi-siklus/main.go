package main

import "fmt"

func main() {
	second := &Node{Value: 2}
	head := &Node{Value: 1, Next: second}
	second.Next = &Node{Value: 3, Next: &Node{Value: 4, Next: second}}
	fmt.Println(HasCycle(head))
}
