package main

import "fmt"

func main() {
	root := &Node{Value: 5, Left: &Node{Value: 3}, Right: &Node{Value: 7}}
	fmt.Println(ContainsBST(root, 7))
}
