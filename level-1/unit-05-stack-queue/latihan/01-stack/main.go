package main

import "fmt"

func main() {
	var s Stack
	s.Push(10)
	s.Push(20)
	fmt.Println(s.Peek())
	fmt.Println(s.Pop())
	fmt.Println(s.Pop())
	fmt.Println(s.Pop())
}
