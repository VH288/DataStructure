package main

import "fmt"

type Node struct {
	Value       int
	Left, Right *Node
}

func main() {
	root := &Node{Value: 2, Left: &Node{Value: 1}, Right: &Node{Value: 3}}
	var preorder, inorder, postorder []int
	var walk func(*Node)
	walk = func(node *Node) {
		if node == nil {
			return
		}
		preorder = append(preorder, node.Value)
		walk(node.Left)
		inorder = append(inorder, node.Value)
		walk(node.Right)
		postorder = append(postorder, node.Value)
	}
	walk(root)

	fmt.Println("preorder:", preorder)
	fmt.Println("inorder:", inorder)
	fmt.Println("postorder:", postorder)
}
