package main

import "fmt"

func main() {
	d := NewDisjointSet(5)
	fmt.Println(d.Union(0, 1))
	fmt.Println(d.Union(1, 2))
	fmt.Println(d.Connected(0, 2))
	fmt.Println(d.Connected(0, 4))
	fmt.Println(d.Components())
}
