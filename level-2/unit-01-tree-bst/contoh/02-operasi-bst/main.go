package main

import "fmt"

type Node struct {
	Value       int
	Left, Right *Node
}

func insert(root *Node, value int) *Node {
	if root == nil {
		return &Node{Value: value}
	}
	switch {
	case value < root.Value:
		root.Left = insert(root.Left, value)
	case value > root.Value:
		root.Right = insert(root.Right, value)
	}
	return root
}

func search(root *Node, target int) bool {
	switch {
	case root == nil:
		return false
	case target == root.Value:
		return true
	case target < root.Value:
		return search(root.Left, target)
	default:
		return search(root.Right, target)
	}
}

func inorder(root *Node, values []int) []int {
	if root == nil {
		return values
	}
	values = inorder(root.Left, values)
	values = append(values, root.Value)
	return inorder(root.Right, values)
}

func main() {
	var root *Node
	for _, value := range []int{5, 3, 7, 4, 4} {
		root = insert(root, value)
	}
	fmt.Println("cari 4:", search(root, 4))
	fmt.Println("cari 6:", search(root, 6))
	fmt.Println("inorder:", inorder(root, nil))
}
