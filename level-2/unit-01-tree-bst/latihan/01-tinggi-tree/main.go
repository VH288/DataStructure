package main

import "fmt"

func main() {
	root := &Node{Value: 2, Left: &Node{Value: 1}, Right: &Node{Value: 3}}
	fmt.Println(Height(root))
}
